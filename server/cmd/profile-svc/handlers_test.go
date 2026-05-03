// See cmd/auth-svc/handlers_test.go for the rationale on stub-vs-testcontainers.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PLACEHOLDER-OWNER/prophunt/server/internal/auth"
)

type stubStore struct {
	mu        sync.Mutex
	profiles  map[string]*Profile
	usernames map[string]string // username -> userID, for unique check
}

func newStubStore() *stubStore {
	return &stubStore{
		profiles:  map[string]*Profile{},
		usernames: map[string]string{},
	}
}

func (s *stubStore) GetByUserID(_ context.Context, userID string) (*Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.profiles[userID]
	if !ok {
		return nil, ErrNotFound
	}
	pCopy := *p
	return &pCopy, nil
}

func (s *stubStore) UpsertOnFirstAccess(_ context.Context, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.profiles[userID]; ok {
		return nil
	}
	s.profiles[userID] = &Profile{
		UserID:    userID,
		MMR:       1500,
		CreatedAt: time.Now(),
	}
	return nil
}

func (s *stubStore) UpdateProfile(_ context.Context, userID string, username, avatarURL *string) (*Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.profiles[userID]
	if !ok {
		return nil, ErrNotFound
	}
	if username != nil {
		if existing, taken := s.usernames[*username]; taken && existing != userID {
			return nil, ErrUsernameTaken
		}
		if p.Username != nil {
			delete(s.usernames, *p.Username)
		}
		s.usernames[*username] = userID
		uname := *username
		p.Username = &uname
	}
	if avatarURL != nil {
		v := *avatarURL
		p.AvatarURL = &v
	}
	pCopy := *p
	return &pCopy, nil
}

func (s *stubStore) IsUsernameTaken(err error) bool { return err == ErrUsernameTaken }

func newTestSetup(t *testing.T) (*handlers, *auth.Signer, *stubStore) {
	t.Helper()
	store := newStubStore()
	signer, err := auth.NewSigner([]byte("test-key-thats-32-bytes-long-foo!"), "test", time.Minute)
	if err != nil {
		t.Fatalf("signer: %v", err)
	}
	h := &handlers{store: store, logger: slog.New(slog.NewTextHandler(testWriter{t}, nil))}
	return h, signer, store
}

type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Log(strings.TrimRight(string(p), "\n"))
	return len(p), nil
}

func authedRequest(t *testing.T, signer *auth.Signer, userID, method, path, body string) *http.Request {
	t.Helper()
	tok, _, err := signer.Issue(userID)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	}
	r.Header.Set("Authorization", "Bearer "+tok)
	return r
}

// runWithAuth chains the real auth middleware in front of the handler, so
// tests exercise the same context-key plumbing production uses.
func runWithAuth(signer *auth.Signer, h func(http.ResponseWriter, *http.Request), r *http.Request) *httptest.ResponseRecorder {
	handler := auth.Middleware(signer)(http.HandlerFunc(h))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func TestGetMe_FirstAccess_LazilyCreatesProfile(t *testing.T) {
	h, signer, store := newTestSetup(t)

	r := authedRequest(t, signer, "user-1", http.MethodGet, "/v1/profile/me", "")
	w := runWithAuth(signer, h.getMe, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d want 200, body=%s", w.Code, w.Body.String())
	}
	var p Profile
	mustDecode(t, w, &p)
	if p.UserID != "user-1" {
		t.Fatalf("user id: got %q want user-1", p.UserID)
	}
	if p.MMR != 1500 {
		t.Fatalf("default mmr: got %d want 1500", p.MMR)
	}
	if _, ok := store.profiles["user-1"]; !ok {
		t.Fatalf("profile not persisted to store")
	}
}

func TestPatchMe_AcceptsValidUsername(t *testing.T) {
	h, signer, _ := newTestSetup(t)
	r := authedRequest(t, signer, "user-2", http.MethodGet, "/v1/profile/me", "")
	runWithAuth(signer, h.getMe, r)

	r = authedRequest(t, signer, "user-2", http.MethodPatch, "/v1/profile/me", `{"username":"good_name"}`)
	w := runWithAuth(signer, h.patchMe, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d want 200, body=%s", w.Code, w.Body.String())
	}
	var p Profile
	mustDecode(t, w, &p)
	if p.Username == nil || *p.Username != "good_name" {
		t.Fatalf("username: %v", p.Username)
	}
}

func TestPatchMe_RejectsBadUsernames(t *testing.T) {
	h, signer, _ := newTestSetup(t)
	cases := []string{
		`{"username":"ab"}`,                                 // too short
		`{"username":"this_is_way_too_long_to_be_valid"}`,   // too long (>20)
		`{"username":"bad name"}`,                           // space
		`{"username":"weird-dash"}`,                         // dash not allowed
		`{"username":"😀"}`,                                  // non-ascii
	}
	for _, body := range cases {
		r := authedRequest(t, signer, "user-3", http.MethodPatch, "/v1/profile/me", body)
		w := runWithAuth(signer, h.patchMe, r)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("body=%s: got %d want 400", body, w.Code)
		}
	}
}

func TestPatchMe_RejectsTakenUsername(t *testing.T) {
	h, signer, _ := newTestSetup(t)

	r := authedRequest(t, signer, "user-A", http.MethodGet, "/v1/profile/me", "")
	runWithAuth(signer, h.getMe, r)
	r = authedRequest(t, signer, "user-B", http.MethodGet, "/v1/profile/me", "")
	runWithAuth(signer, h.getMe, r)

	r = authedRequest(t, signer, "user-A", http.MethodPatch, "/v1/profile/me", `{"username":"shared"}`)
	if w := runWithAuth(signer, h.patchMe, r); w.Code != http.StatusOK {
		t.Fatalf("first claim: got %d want 200, body=%s", w.Code, w.Body.String())
	}
	r = authedRequest(t, signer, "user-B", http.MethodPatch, "/v1/profile/me", `{"username":"shared"}`)
	if w := runWithAuth(signer, h.patchMe, r); w.Code != http.StatusConflict {
		t.Fatalf("second claim: got %d want 409", w.Code)
	}
}

func TestGetMe_RejectsMissingAuth(t *testing.T) {
	h, signer, _ := newTestSetup(t)
	r := httptest.NewRequest(http.MethodGet, "/v1/profile/me", nil)
	w := runWithAuth(signer, h.getMe, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status: got %d want 401", w.Code)
	}
}

func mustDecode(t *testing.T, w *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.NewDecoder(bytes.NewReader(w.Body.Bytes())).Decode(dst); err != nil {
		t.Fatalf("decode: %v, body=%s", err, w.Body.String())
	}
}
