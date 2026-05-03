package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/PLACEHOLDER-OWNER/prophunt/server/internal/auth"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MMRLookup resolves a user_id to their current MMR. Defaults to 1500 when
// no profile row exists yet (e.g. brand-new account).
type MMRLookup interface {
	Lookup(ctx context.Context, userID string) (int, error)
}

type mmrLookup struct {
	pool *pgxpool.Pool
}

func (m *mmrLookup) Lookup(ctx context.Context, userID string) (int, error) {
	var mmr int
	err := m.pool.QueryRow(ctx,
		`SELECT mmr_rating FROM profiles WHERE id = $1`,
		userID,
	).Scan(&mmr)
	if err != nil {
		if err == pgx.ErrNoRows {
			return 1500, nil
		}
		return 0, err
	}
	return mmr, nil
}

type handlers struct {
	queue    *queue
	mmrStore MMRLookup
	logger   *slog.Logger
}

type joinResponse struct {
	UserID string `json:"user_id"`
	MMR    int    `json:"mmr"`
	Status string `json:"status"`
}

func (h *handlers) join(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "missing_claims")
		return
	}
	mmr, err := h.mmrStore.Lookup(r.Context(), claims.UserID)
	if err != nil {
		h.logger.Error("mmr lookup", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "mmr_lookup_failed")
		return
	}
	added := h.queue.upsert(claims.UserID, mmr)
	status := "queued"
	if !added {
		status = "already_queued"
	}
	writeJSON(w, http.StatusOK, joinResponse{UserID: claims.UserID, MMR: mmr, Status: status})
}

func (h *handlers) status(w http.ResponseWriter, r *http.Request) {
	snap := h.queue.snapshot()
	writeJSON(w, http.StatusOK, snap)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}
