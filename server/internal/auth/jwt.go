package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// MinSigningKeyBytes is the floor we refuse to start under. HS256 needs at
// least the hash output size of bytes for the security claim to hold.
const MinSigningKeyBytes = 32

// Claims is the JWT payload we issue. Embeds RegisteredClaims so iss/exp/iat
// are part of the same struct.
//
// Role is empty for normal user tokens. Set it via IssueWithRole when
// minting privileged tokens (e.g. "admin" for telemetry-svc's
// /v1/events/recent endpoint). The omitempty tag keeps standard tokens
// the same shape as before this field was added — backward compatible
// with consumers that don't expect it.
type Claims struct {
	UserID string `json:"sub"`
	Role   string `json:"role,omitempty"`
	jwt.RegisteredClaims
}

// Signer issues and verifies HS256 access tokens. It is safe to share across
// goroutines.
type Signer struct {
	key    []byte
	issuer string
	ttl    time.Duration
}

// NewSigner returns a Signer configured for HS256. Refuses keys shorter than
// MinSigningKeyBytes — short keys defeat HMAC-SHA256's strength claim.
func NewSigner(key []byte, issuer string, ttl time.Duration) (*Signer, error) {
	if len(key) < MinSigningKeyBytes {
		return nil, fmt.Errorf("jwt signing key must be at least %d bytes (got %d)", MinSigningKeyBytes, len(key))
	}
	if ttl <= 0 {
		return nil, errors.New("jwt ttl must be positive")
	}
	return &Signer{key: key, issuer: issuer, ttl: ttl}, nil
}

// Issue mints a regular (no role) token for userID expiring ttl from now.
func (s *Signer) Issue(userID string) (token string, expiresAt time.Time, err error) {
	return s.IssueWithRole(userID, "")
}

// IssueWithRole mints a token with the given role claim. Use "admin" for
// privileged tokens consumed by admin-only endpoints.
func (s *Signer) IssueWithRole(userID, role string) (token string, expiresAt time.Time, err error) {
	expiresAt = time.Now().Add(s.ttl)
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(s.key)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expiresAt, nil
}

// Verify parses and validates tokenStr, returning its claims if the
// signature, expiry, and signing method check out.
func (s *Signer) Verify(tokenStr string) (*Claims, error) {
	var claims Claims
	_, err := jwt.ParseWithClaims(tokenStr, &claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.key, nil
	})
	if err != nil {
		return nil, err
	}
	return &claims, nil
}
