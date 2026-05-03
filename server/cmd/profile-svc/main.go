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
	"github.com/redis/go-redis/v9"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

const migrationsTable = "schema_migrations_profile"

type config struct {
	Port              string        `envconfig:"PORT" default:"8082"`
	DatabaseURL       string        `envconfig:"DATABASE_URL" required:"true"`
	JWTSigningKey     string        `envconfig:"JWT_SIGNING_KEY" required:"true"`
	JWTIssuer         string        `envconfig:"JWT_ISSUER" default:"prophunt-auth"`
	AccessTokenTTL    time.Duration `envconfig:"ACCESS_TOKEN_TTL" default:"15m"`
	RunMigrations     bool          `envconfig:"RUN_MIGRATIONS" default:"true"`
	RunMigrationsOnly bool          `envconfig:"RUN_MIGRATIONS_ONLY" default:"false"`
	MigrateRetries    int           `envconfig:"MIGRATE_RETRIES" default:"30"`
	MigrateRetryWait  time.Duration `envconfig:"MIGRATE_RETRY_WAIT" default:"2s"`
	// REDIS_URL enables rank percentile in /v1/profile/me. If unset the
	// field is omitted from responses (i.e. Phase 5 behaviour).
	RedisURL string `envconfig:"REDIS_URL" default:""`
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

	signer, err := auth.NewSigner([]byte(cfg.JWTSigningKey), cfg.JWTIssuer, cfg.AccessTokenTTL)
	if err != nil {
		logger.Error("signer", "error", err.Error())
		os.Exit(1)
	}

	var ranker Ranker
	if cfg.RedisURL != "" {
		opts, err := redis.ParseURL(cfg.RedisURL)
		if err != nil {
			logger.Error("redis parse", "error", err.Error())
			os.Exit(1)
		}
		rdb := redis.NewClient(opts)
		defer func() { _ = rdb.Close() }()
		if err := rdb.Ping(ctx).Err(); err != nil {
			logger.Error("redis ping", "error", err.Error())
			os.Exit(1)
		}
		ranker = &redisRanker{rdb: rdb}
	}

	store := NewPgStore(pool)
	h := &handlers{store: store, logger: logger, ranker: ranker}

	srv := httpx.New(":"+cfg.Port, logger, func(r chi.Router) {
		r.Route("/v1/profile", func(r chi.Router) {
			r.Use(auth.Middleware(signer))
			r.Get("/me", h.getMe)
			r.Patch("/me", h.patchMe)
		})
	})

	go func() {
		logger.Info("listening", "addr", ":"+cfg.Port, "redis_enabled", ranker != nil)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server", "error", err.Error())
			os.Exit(1)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	logger.Info("shutting down")

	shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutCancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		logger.Error("shutdown", "error", err.Error())
	}
}

// runMigrationsWithRetry retries on transient errors. profile-svc's
// migration depends on auth-svc's users table existing, so first-boot races
// are normal until auth-svc's migration completes.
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
