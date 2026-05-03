package main

import (
	"context"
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

type config struct {
	Port           string        `envconfig:"PORT" default:"8084"`
	DatabaseURL    string        `envconfig:"DATABASE_URL" required:"true"`
	JWTSigningKey  string        `envconfig:"JWT_SIGNING_KEY" required:"true"`
	JWTIssuer      string        `envconfig:"JWT_ISSUER" default:"prophunt-auth"`
	AccessTokenTTL time.Duration `envconfig:"ACCESS_TOKEN_TTL" default:"15m"`

	MatchSize    int           `envconfig:"MATCH_SIZE" default:"12"`
	MMRWindow    int           `envconfig:"MMR_WINDOW" default:"200"`
	TickInterval time.Duration `envconfig:"TICK_INTERVAL" default:"5s"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	var cfg config
	if err := envconfig.Process("", &cfg); err != nil {
		logger.Error("config", "error", err.Error())
		os.Exit(1)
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

	queue := newQueue()
	matcher := &matcher{
		queue:     queue,
		matchSize: cfg.MatchSize,
		mmrWindow: cfg.MMRWindow,
		logger:    logger,
	}

	go matcher.run(ctx, cfg.TickInterval)

	h := &handlers{
		queue:    queue,
		mmrStore: &mmrLookup{pool: pool},
		logger:   logger,
	}

	srv := httpx.New(":"+cfg.Port, logger, func(r chi.Router) {
		r.Route("/v1/queue", func(r chi.Router) {
			r.Group(func(r chi.Router) {
				r.Use(auth.Middleware(signer))
				r.Post("/join", h.join)
			})
			r.Get("/status", h.status)
		})
	})

	go func() {
		logger.Info("listening", "addr", ":"+cfg.Port, "match_size", cfg.MatchSize, "mmr_window", cfg.MMRWindow)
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
