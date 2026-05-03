package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/PLACEHOLDER-OWNER/prophunt/server/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

// Store is the persistence boundary the handlers depend on. Implemented in
// store.go by a postgres-backed type and mocked in tests.
type Store interface {
	CreateUser(ctx context.Context, email, passwordHash string) (id string, err error)
	GetUserByEmail(ctx context.Context, email string) (id, passwordHash string, err error)
	StoreRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	GetRefreshToken(ctx context.Context, tokenHash string) (userID string, expiresAt time.Time, revoked bool, err error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
}

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
)

type handlers struct {
	store           Store
	signer          *auth.Signer
	refreshTokenTTL time.Duration
	logger          *slog.Logger
}

type credsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type tokenPair struct {
	AccessToken  string    `json:"access_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	RefreshToken string    `json:"refresh_token"`
	UserID       string    `json:"user_id"`
}

func (h *handlers) register(w http.ResponseWriter, r *http.Request) {
	var req credsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if !looksLikeEmail(req.Email) {
		writeError(w, http.StatusBadRequest, "invalid_email")
		return
	}
	if len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest, "weak_password")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "hash_failed")
		return
	}
	id, err := h.store.CreateUser(r.Context(), req.Email, string(hash))
	if errors.Is(err, ErrAlreadyExists) {
		writeError(w, http.StatusConflict, "email_taken")
		return
	}
	if err != nil {
		h.logger.Error("create user", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "create_failed")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"user_id": id})
}

func (h *handlers) login(w http.ResponseWriter, r *http.Request) {
	var req credsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	id, hash, err := h.store.GetUserByEmail(r.Context(), req.Email)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials")
		return
	}
	if err != nil {
		h.logger.Error("lookup user", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "lookup_failed")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid_credentials")
		return
	}
	tokens, err := h.issueTokenPair(r.Context(), id)
	if err != nil {
		h.logger.Error("issue tokens", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "token_issue_failed")
		return
	}
	writeJSON(w, http.StatusOK, tokens)
}

func (h *handlers) refresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	if req.RefreshToken == "" {
		writeError(w, http.StatusBadRequest, "missing_token")
		return
	}
	hashed := hashToken(req.RefreshToken)

	userID, expiresAt, revoked, err := h.store.GetRefreshToken(r.Context(), hashed)
	if errors.Is(err, ErrNotFound) || revoked || time.Now().After(expiresAt) {
		writeError(w, http.StatusUnauthorized, "invalid_refresh")
		return
	}
	if err != nil {
		h.logger.Error("lookup refresh", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "lookup_failed")
		return
	}
	// Rotate: revoke the old token before issuing the next pair so a stolen
	// token can't be used twice.
	if err := h.store.RevokeRefreshToken(r.Context(), hashed); err != nil {
		h.logger.Error("revoke refresh", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "revoke_failed")
		return
	}
	tokens, err := h.issueTokenPair(r.Context(), userID)
	if err != nil {
		h.logger.Error("issue tokens", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "token_issue_failed")
		return
	}
	writeJSON(w, http.StatusOK, tokens)
}

func (h *handlers) logout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	if req.RefreshToken == "" {
		writeError(w, http.StatusBadRequest, "missing_token")
		return
	}
	if err := h.store.RevokeRefreshToken(r.Context(), hashToken(req.RefreshToken)); err != nil {
		h.logger.Error("revoke refresh", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "revoke_failed")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) issueTokenPair(ctx context.Context, userID string) (tokenPair, error) {
	access, exp, err := h.signer.Issue(userID)
	if err != nil {
		return tokenPair{}, err
	}
	refresh, err := generateOpaqueToken()
	if err != nil {
		return tokenPair{}, err
	}
	if err := h.store.StoreRefreshToken(ctx, userID, hashToken(refresh), time.Now().Add(h.refreshTokenTTL)); err != nil {
		return tokenPair{}, err
	}
	return tokenPair{
		AccessToken:  access,
		ExpiresAt:    exp,
		RefreshToken: refresh,
		UserID:       userID,
	}, nil
}

func generateOpaqueToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func hashToken(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func looksLikeEmail(s string) bool {
	at := strings.IndexByte(s, '@')
	if at <= 0 || at == len(s)-1 {
		return false
	}
	dot := strings.LastIndexByte(s, '.')
	return dot > at+1 && dot < len(s)-1
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}
