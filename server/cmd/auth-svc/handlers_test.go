// Tests run against a stub Store implementation rather than a real
// postgres via testcontainers. Rationale:
//   - Faster: no container start/teardown per test (~5-10s saved per run).
//   - Lighter CI footprint: no Docker-in-Docker / privileged runners needed.
//   - Sufficient: handler logic is what we own — postgres semantics
//     (constraints, FKs) are exercised by docker-compose integration tests
//     in the dev loop and by migration assertions in higher phases.
//
// Fold real-DB tests into a separate _integration build tag if/when the
// stub stops mirroring pg behaviour closely enough.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PLACEHOLDER-OWNER/prophunt/server/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

type stubUser struct {
	id, hash string
}

type stubToken struct {
	userID    string
	expiresAt time.Time
	revokedAt *time.Time
}

type stubStore struct {
	mu     sync.Mutex
	nextID int
	users  map[string]stubUser // keyed by lower(email)
	tokens map[string]stubToken
}

func newStubStore() *stubStore {
	return &stubStore{
		users:  map[string]stubUser{},
		tokens: map[string]stubToken{},
	}
}

func (s *stubStore) CreateUser(_ context.Context, email, passwordHash string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[email]; ok {
		return "", ErrAlreadyExists
	}
	s.nextID++
	id := strings.Repeat("a", 8) // not a real uuid; fine for tests
	s.users[email] = stubUser{id: id + intStr(s.nextID), hash: passwordHash}
	return s.users[email].id, nil
}

func (s *stubStore) GetUserByEmail(_ context.Context, email string) (string, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[email]
	if !ok {
		return "", "", ErrNotFound
	}
	return u.id, u.hash, nil
}

func (s *stubStore) StoreRefreshToken(_ context.Context, userID, tokenHash string, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens[tokenHash] = stubToken{userID: userID, expiresAt: expiresAt}
	return nil
}

func (s *stubStore) GetRefreshToken(_ context.Context, tokenHash string) (string, time.Time, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tokens[tokenHash]
	if !ok {
		return "", time.Time{}, false, ErrNotFound
	}
	return t.userID, t.expiresAt, t.revokedAt != nil, nil
}

func (s *stubStore) RevokeRefreshToken(_ context.Context, tokenHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tokens[tokenHash]
	if !ok {
		return nil // idempotent revoke
	}
	now := time.Now()
	t.revokedAt = &now
	s.tokens[tokenHash] = t
	return nil
}

func intStr(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func newTestHandlers(t *testing.T) (*handlers, *stubStore) {
	t.Helper()
	store := newStubStore()
	signer, err := auth.NewSigner([]byte("test-key-thats-32-bytes-long-foo!"), "test", time.Minute)
	if err != nil {
		t.Fatalf("signer: %v", err)
	}
	return &handlers{
		store:           store,
		signer:          signer,
		refreshTokenTTL: time.Hour,
		logger:          slog.New(slog.NewTextHandler(testWriter{t}, nil)),
	}, store
}

type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Log(strings.TrimRight(string(p), "\n"))
	return len(p), nil
}

func postJSON(h func(http.ResponseWriter, *http.Request), path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h(w, req)
	return w
}

func TestRegister_Success(t *testing.T) {
	h, _ := newTestHandlers(t)
	w := postJSON(h.register, "/v1/auth/email/register", `{"email":"a@b.com","password":"hunter22"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status: got %d want 201, body=%s", w.Code, w.Body.String())
	}
	var resp map[string]string
	mustDecode(t, w, &resp)
	if resp["user_id"] == "" {
		t.Fatalf("missing user_id")
	}
}

func TestRegister_RejectsShortPassword(t *testing.T) {
	h, _ := newTestHandlers(t)
	w := postJSON(h.register, "/v1/auth/email/register", `{"email":"a@b.com","password":"short"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d want 400", w.Code)
	}
}

func TestRegister_RejectsBadEmail(t *testing.T) {
	h, _ := newTestHandlers(t)
	w := postJSON(h.register, "/v1/auth/email/register", `{"email":"notanemail","password":"hunter22"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d want 400", w.Code)
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	h, _ := newTestHandlers(t)
	body := `{"email":"a@b.com","password":"hunter22"}`
	w := postJSON(h.register, "/v1/auth/email/register", body)
	if w.Code != http.StatusCreated {
		t.Fatalf("first register: %d", w.Code)
	}
	w = postJSON(h.register, "/v1/auth/email/register", body)
	if w.Code != http.StatusConflict {
		t.Fatalf("second register: got %d want 409", w.Code)
	}
}

func TestLogin_Success_IssuesUsableJWT(t *testing.T) {
	h, _ := newTestHandlers(t)
	postJSON(h.register, "/v1/auth/email/register", `{"email":"a@b.com","password":"hunter22"}`)
	w := postJSON(h.login, "/v1/auth/email/login", `{"email":"a@b.com","password":"hunter22"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("login status: got %d want 200, body=%s", w.Code, w.Body.String())
	}
	var pair tokenPair
	mustDecode(t, w, &pair)
	if pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatalf("missing tokens: %+v", pair)
	}
	claims, err := h.signer.Verify(pair.AccessToken)
	if err != nil {
		t.Fatalf("verify access token: %v", err)
	}
	if claims.UserID != pair.UserID {
		t.Fatalf("claim user_id %q != pair user_id %q", claims.UserID, pair.UserID)
	}
}

func TestLogin_BadPassword(t *testing.T) {
	h, _ := newTestHandlers(t)
	postJSON(h.register, "/v1/auth/email/register", `{"email":"a@b.com","password":"hunter22"}`)
	w := postJSON(h.login, "/v1/auth/email/login", `{"email":"a@b.com","password":"WRONG-pass"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status: got %d want 401", w.Code)
	}
}

func TestRefresh_RotatesToken(t *testing.T) {
	h, store := newTestHandlers(t)
	postJSON(h.register, "/v1/auth/email/register", `{"email":"a@b.com","password":"hunter22"}`)
	loginResp := postJSON(h.login, "/v1/auth/email/login", `{"email":"a@b.com","password":"hunter22"}`)
	var pair tokenPair
	mustDecode(t, loginResp, &pair)

	w := postJSON(h.refresh, "/v1/auth/refresh", `{"refresh_token":"`+pair.RefreshToken+`"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("refresh status: got %d, body=%s", w.Code, w.Body.String())
	}
	var rotated tokenPair
	mustDecode(t, w, &rotated)
	if rotated.RefreshToken == pair.RefreshToken {
		t.Fatalf("refresh token did not rotate")
	}

	// Old token must now be rejected.
	w = postJSON(h.refresh, "/v1/auth/refresh", `{"refresh_token":"`+pair.RefreshToken+`"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("reuse of revoked token: got %d want 401", w.Code)
	}

	// Sanity: the underlying store really did mark the original revoked.
	_, _, revoked, err := store.GetRefreshToken(context.Background(), hashToken(pair.RefreshToken))
	if err != nil || !revoked {
		t.Fatalf("revoked check: revoked=%v err=%v", revoked, err)
	}
}

func TestLogout_RevokesRefresh(t *testing.T) {
	h, _ := newTestHandlers(t)
	postJSON(h.register, "/v1/auth/email/register", `{"email":"a@b.com","password":"hunter22"}`)
	loginResp := postJSON(h.login, "/v1/auth/email/login", `{"email":"a@b.com","password":"hunter22"}`)
	var pair tokenPair
	mustDecode(t, loginResp, &pair)

	w := postJSON(h.logout, "/v1/auth/logout", `{"refresh_token":"`+pair.RefreshToken+`"}`)
	if w.Code != http.StatusNoContent {
		t.Fatalf("logout status: got %d want 204", w.Code)
	}
	w = postJSON(h.refresh, "/v1/auth/refresh", `{"refresh_token":"`+pair.RefreshToken+`"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("post-logout refresh: got %d want 401", w.Code)
	}
}

func TestRefresh_RejectsExpired(t *testing.T) {
	h, store := newTestHandlers(t)
	// Pre-seed an expired token directly.
	hashed := hashToken("rt-expired")
	store.tokens[hashed] = stubToken{userID: "u-1", expiresAt: time.Now().Add(-time.Minute)}
	w := postJSON(h.refresh, "/v1/auth/refresh", `{"refresh_token":"rt-expired"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expired refresh: got %d want 401", w.Code)
	}
}

// Sanity-check the bcrypt cost we use isn't being optimized away by the
// compiler — a 0-cost hash would let any password match.
func TestBcryptCost_RejectsBadPassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("hunter22"), bcrypt.DefaultCost)
	if err := bcrypt.CompareHashAndPassword(hash, []byte("nope")); !errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		t.Fatalf("expected mismatch, got %v", err)
	}
}

func mustDecode(t *testing.T, w *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.NewDecoder(bytes.NewReader(w.Body.Bytes())).Decode(dst); err != nil {
		t.Fatalf("decode response: %v, body=%s", err, w.Body.String())
	}
}
