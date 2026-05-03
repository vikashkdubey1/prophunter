package main

import (
	"context"
	"embed"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/PLACEHOLDER-OWNER/prophunt/server/internal/auth"
	"github.com/PLACEHOLDER-OWNER/prophunt/server/internal/db"
	"github.com/PLACEHOLDER-OWNER/prophunt/server/internal/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/kelseyhightower/envconfig"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

const migrationsTable = "schema_migrations_telemetry"

type config struct {
	Port              string        `envconfig:"PORT" default:"8085"`
	DatabaseURL       string        `envconfig:"DATABASE_URL" required:"true"`
	JWTSigningKey     string        `envconfig:"JWT_SIGNING_KEY" required:"true"`
	JWTIssuer         string        `envconfig:"JWT_ISSUER" default:"prophunt-auth"`
	AccessTokenTTL    time.Duration `envconfig:"ACCESS_TOKEN_TTL" default:"15m"`
	IngestKey         string        `envconfig:"TELEMETRY_INGEST_KEY" required:"true"`
	RunMigrations     bool          `envconfig:"RUN_MIGRATIONS" default:"true"`
	RunMigrationsOnly bool          `envconfig:"RUN_MIGRATIONS_ONLY" default:"false"`
	MigrateRetries    int           `envconfig:"MIGRATE_RETRIES" default:"30"`
	MigrateRetryWait  time.Duration `envconfig:"MIGRATE_RETRY_WAIT" default:"2s"`
	PartitionDaysAhead int          `envconfig:"PARTITION_DAYS_AHEAD" default:"30"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	var cfg config
	if err := envconfig.Process("", &cfg); err != nil {
		logger.Error("config", "error", err.Error())
		os.Exit(1)
	}

	if cfg.RunMigrations || cfg.RunMigrationsOnly {
		if err := runMigrationsWithRetry(logger, cfg); err != nil {
			logger.Error("migrate", "error", err.Error())
			os.Exit(1)
		}
		if cfg.RunMigrationsOnly {
			logger.Info("migrations complete; RUN_MIGRATIONS_ONLY set, exiting")
			return
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("db open", "error", err.Error())
		os.Exit(1)
	}
	defer pool.Close()

	if err := ensurePartitions(ctx, pool, cfg.PartitionDaysAhead); err != nil {
		logger.Error("ensure partitions", "error", err.Error())
		os.Exit(1)
	}
	startPartitionMaintenance(ctx, logger, pool, cfg.PartitionDaysAhead)

	signer, err := auth.NewSigner([]byte(cfg.JWTSigningKey), cfg.JWTIssuer, cfg.AccessTokenTTL)
	if err != nil {
		logger.Error("signer", "error", err.Error())
		os.Exit(1)
	}

	h := &handlers{store: &pgStore{pool: pool}, logger: logger}

	srv := httpx.New(":"+cfg.Port, logger, func(r chi.Router) {
		r.Route("/v1/events", func(r chi.Router) {
			r.Group(func(r chi.Router) {
				r.Use(internalTokenMiddleware(cfg.IngestKey))
				r.Post("/", h.ingest)
			})
			r.Group(func(r chi.Router) {
				r.Use(auth.Middleware(signer))
				r.Use(adminOnlyMiddleware())
				r.Get("/recent", h.recent)
			})
		})
	})

	go func() {
		logger.Info("listening", "addr", ":"+cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server", "error", err.Error())
			os.Exit(1)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	logger.Info("shutting down")
	cancel()

	shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutCancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		logger.Error("shutdown", "error", err.Error())
	}
}

func runMigrationsWithRetry(logger *slog.Logger, cfg config) error {
	var lastErr error
	for attempt := 1; attempt <= cfg.MigrateRetries; attempt++ {
		err := db.Migrate(cfg.DatabaseURL, migrationsFS, "migrations", migrationsTable)
		if err == nil {
			return nil
		}
		lastErr = err
		logger.Warn("migrate retry", "attempt", attempt, "error", err.Error())
		time.Sleep(cfg.MigrateRetryWait)
	}
	return lastErr
}

func internalTokenMiddleware(expected string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Ingest-Token") != expected {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"forbidden"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func adminOnlyMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.ClaimsFromContext(r.Context())
			if !ok || claims.Role != "admin" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"error":"admin_only"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
