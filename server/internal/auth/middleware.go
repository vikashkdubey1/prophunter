package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

// Verifier is the subset of Signer that the middleware needs; defining it
// as a tiny interface keeps the middleware test-friendly.
type Verifier interface {
	Verify(token string) (*Claims, error)
}

type ctxKey int

const claimsCtxKey ctxKey = 0

// Middleware enforces a Bearer token on the request. On success the
// resolved *Claims are placed on the request context; on failure a 401
// JSON error is written and the next handler is not invoked.
func Middleware(v Verifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authz := r.Header.Get("Authorization")
			if !strings.HasPrefix(authz, "Bearer ") {
				writeUnauth(w, "missing_bearer")
				return
			}
			tok := strings.TrimSpace(strings.TrimPrefix(authz, "Bearer "))
			if tok == "" {
				writeUnauth(w, "empty_token")
				return
			}
			claims, err := v.Verify(tok)
			if err != nil {
				writeUnauth(w, "invalid_token")
				return
			}
			ctx := context.WithValue(r.Context(), claimsCtxKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ClaimsFromContext returns the claims attached by Middleware, if any.
func ClaimsFromContext(ctx context.Context) (*Claims, bool) {
	c, ok := ctx.Value(claimsCtxKey).(*Claims)
	return c, ok
}

func writeUnauth(w http.ResponseWriter, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
}
