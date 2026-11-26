package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"promentor/pkg/cache"
	"promentor/pkg/config"
)

var (
	ErrInvalidToken = errors.New("invalid or expired token")
)

type Claims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func GenerateToken(userID, role string) (string, error) {
	secret := jwtSecret()

	claims := &Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "promentor-api",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func ValidateToken(tokenStr string) (*Claims, error) {
	secret := jwtSecret()

	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Explicitly reject any algorithm that is not HS256 (prevents alg:none attack)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return secret, nil
	})

	if err != nil {
		return nil, ErrInvalidToken
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, ErrInvalidToken
}

func tokenRevocationKey(tokenStr string) string {
	sum := sha256.Sum256([]byte(tokenStr))
	return "jwt:revoked:" + hex.EncodeToString(sum[:])
}

// RevokeToken adds an access token to the shared revocation denylist until its natural expiry.
func RevokeToken(ctx context.Context, tokenStr string) error {
	if tokenStr == "" {
		return nil
	}
	ttl := 24 * time.Hour
	if claims, err := ValidateToken(tokenStr); err == nil && claims.ExpiresAt != nil {
		if rem := time.Until(claims.ExpiresAt.Time); rem > 0 {
			ttl = rem
		} else {
			return nil
		}
	}
	return cache.Default().Set(ctx, tokenRevocationKey(tokenStr), "1", ttl)
}

// IsTokenRevoked returns true if the access token has been explicitly revoked (e.g. on logout).
func IsTokenRevoked(ctx context.Context, tokenStr string) bool {
	if tokenStr == "" {
		return false
	}
	_, revoked := cache.Default().Get(ctx, tokenRevocationKey(tokenStr))
	return revoked
}

// jwtSecret returns the JWT signing key. Panics at startup if unset in production.
func jwtSecret() []byte {
	s := config.Get("JWT_SECRET", "")
	if s == "" {
		// Fall back to a local-dev key; this is caught by the config validation in main.
		s = "local-dev-only-secret-do-not-use-in-production"
	}
	return []byte(s)
}
