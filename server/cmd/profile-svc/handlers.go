package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/PLACEHOLDER-OWNER/prophunt/server/internal/auth"
)

// Profile is the JSON representation returned by /v1/profile/me.
// RankPercentile is populated from Redis when REDIS_URL is configured;
// nil otherwise (and omitted from JSON when nil via the "omitempty" tag).
type Profile struct {
	UserID         string    `json:"user_id"`
	Username       *string   `json:"username"`
	AvatarURL      *string   `json:"avatar_url"`
	MMR            int       `json:"mmr"`
	RankPercentile *float64  `json:"rank_percentile,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// Store is the persistence boundary for profile-svc. Implemented by
// pgStore in store.go.
type Store interface {
	GetByUserID(ctx context.Context, userID string) (*Profile, error)
	UpsertOnFirstAccess(ctx context.Context, userID string) error
	UpdateProfile(ctx context.Context, userID string, username, avatarURL *string) (*Profile, error)
	IsUsernameTaken(err error) bool
}

var (
	ErrNotFound      = errors.New("not found")
	ErrUsernameTaken = errors.New("username taken")
)

type handlers struct {
	store  Store
	logger *slog.Logger
	ranker Ranker // may be nil when Redis is not configured
}

var usernameRe = regexp.MustCompile(`^[A-Za-z0-9_]{3,20}$`)

func (h *handlers) getMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "missing_claims")
		return
	}
	p, err := h.store.GetByUserID(r.Context(), claims.UserID)
	if errors.Is(err, ErrNotFound) {
		// First time this user has hit the profile service — create their
		// profile lazily so we don't need cross-service coordination on
		// signup.
		if err := h.store.UpsertOnFirstAccess(r.Context(), claims.UserID); err != nil {
			h.logger.Error("upsert profile", "error", err.Error())
			writeError(w, http.StatusInternalServerError, "init_failed")
			return
		}
		p, err = h.store.GetByUserID(r.Context(), claims.UserID)
	}
	if err != nil {
		h.logger.Error("get profile", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "lookup_failed")
		return
	}
	h.attachRank(r.Context(), p)
	writeJSON(w, http.StatusOK, p)
}

func (h *handlers) patchMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "missing_claims")
		return
	}
	var req struct {
		Username  *string `json:"username,omitempty"`
		AvatarURL *string `json:"avatar_url,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	if req.Username != nil && !usernameRe.MatchString(*req.Username) {
		writeError(w, http.StatusBadRequest, "invalid_username")
		return
	}

	// Make sure the profile row exists before patching.
	if _, err := h.store.GetByUserID(r.Context(), claims.UserID); errors.Is(err, ErrNotFound) {
		if err := h.store.UpsertOnFirstAccess(r.Context(), claims.UserID); err != nil {
			h.logger.Error("upsert profile", "error", err.Error())
			writeError(w, http.StatusInternalServerError, "init_failed")
			return
		}
	}

	p, err := h.store.UpdateProfile(r.Context(), claims.UserID, req.Username, req.AvatarURL)
	if errors.Is(err, ErrUsernameTaken) {
		writeError(w, http.StatusConflict, "username_taken")
		return
	}
	if err != nil {
		h.logger.Error("update profile", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "update_failed")
		return
	}
	h.attachRank(r.Context(), p)
	writeJSON(w, http.StatusOK, p)
}

// attachRank populates p.RankPercentile from the ranker when configured.
// Best-effort: a Redis hiccup logs and leaves the field nil rather than
// failing the whole request.
func (h *handlers) attachRank(ctx context.Context, p *Profile) {
	if h.ranker == nil || p == nil {
		return
	}
	pct, err := h.ranker.Percentile(ctx, p.UserID)
	if err != nil {
		h.logger.Warn("rank lookup", "error", err.Error())
		return
	}
	p.RankPercentile = pct
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}
