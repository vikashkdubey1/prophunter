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

	"github.com/PLACEHOLDER-OWNER/prophunt/server/internal/db"
	"github.com/PLACEHOLDER-OWNER/prophunt/server/internal/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/kelseyhightower/envconfig"
	"github.com/redis/go-redis/v9"
)

type config struct {
	Port          string `envconfig:"PORT" default:"8083"`
	DatabaseURL   string `envconfig:"DATABASE_URL" required:"true"`
	RedisURL      string `envconfig:"REDIS_URL" required:"true"`
	InternalToken string `envconfig:"INTERNAL_TOKEN" required:"true"`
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

	rdbOpts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		logger.Error("redis parse", "error", err.Error())
		os.Exit(1)
	}
	rdb := redis.NewClient(rdbOpts)
	defer func() { _ = rdb.Close() }()
	if err := rdb.Ping(ctx).Err(); err != nil {
		logger.Error("redis ping", "error", err.Error())
		os.Exit(1)
	}

	// Rebuild the leaderboard ZSET if Redis was wiped or this is a fresh
	// stack — guarantees /v1/leaderboard returns sane data even on first
	// boot before any match has finished.
	if err := rebuildLeaderboardIfMissing(ctx, logger, pool, rdb); err != nil {
		logger.Error("rebuild leaderboard", "error", err.Error())
		os.Exit(1)
	}

	h := &handlers{
		store:         &pgStore{pool: pool},
		rdb:           rdb,
		internalToken: cfg.InternalToken,
		logger:        logger,
	}

	srv := httpx.New(":"+cfg.Port, logger, func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Group(func(r chi.Router) {
				r.Use(internalTokenMiddleware(cfg.InternalToken))
				r.Post("/mmr/match-result", h.submitResult)
			})
			r.Get("/leaderboard", h.leaderboard)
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

	shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutCancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		logger.Error("shutdown", "error", err.Error())
	}
}

func internalTokenMiddleware(expected string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Internal-Token") != expected {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"forbidden"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
