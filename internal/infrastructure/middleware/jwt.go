// Package middleware provides JWT issuance, parsing, and Fiber access protection.
package middleware

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"github.com/woonmapao/random-app/internal/ports"
)

const (
	tokenTypeAccess  = "access"
	tokenTypeRefresh = "refresh"
)

// Manager issues and validates JWTs and provides Fiber middleware.
type Manager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

type AppClaims struct {
	Username  string `json:"username"`
	TokenType string `json:"typ"`
	jwt.RegisteredClaims
}

var _ ports.TokenManager = (*Manager)(nil)

// NewManager creates a JWT manager with fixed access (15m) and refresh (7d) TTLs
func NewManager(secret string) *Manager {
	return &Manager{
		secret:     []byte(secret),
		accessTTL:  15 * time.Minute,
		refreshTTL: 7 * 24 * time.Hour,
	}
}

// IssuePair returns signed access and refresh tokens for the given user
func (m *Manager) IssuePair(userID uint, username string) (accessToken, refreshToken string, err error) {
	access, err := m.sign(userID, username, tokenTypeAccess, m.accessTTL)
	if err != nil {
		return "", "", err
	}
	refresh, err := m.sign(userID, username, tokenTypeRefresh, m.refreshTTL)
	if err != nil {
		return "", "", err
	}

	return access, refresh, nil
}

// ParseRefreshToken validates a refresh JWT and returns the user identity
func (m *Manager) ParseRefreshToken(refreshToken string) (userID uint, username string, err error) {
	return m.parseToken(refreshToken, tokenTypeRefresh)
}

func (m *Manager) sign(userID uint, username, typ string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := AppClaims{
		Username:  username,
		TokenType: typ,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(userID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}

	return signed, nil
}

// RequireAccess validates the access JWT from the Authorization: Bearer header and sets Fiber locals.
// On failure it responds with 401 JSON (for API clients and fetch-based pages).
func (m *Manager) RequireAccess() fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw, err := bearerFromAuthorization(c)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "missing or invalid authorization"})
		}
		userID, username, err := m.parseToken(raw, tokenTypeAccess)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid or expired access token"})
		}
		c.Locals("userID", userID)
		c.Locals("username", username)

		return c.Next()
	}
}

func (m *Manager) parseToken(raw, wantType string) (uint, string, error) {
	claims := &AppClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil {
		return 0, "", fmt.Errorf("parse jwt: %w", err)
	}
	if !token.Valid {
		return 0, "", fmt.Errorf("invalid token")
	}
	if claims.TokenType != wantType {
		return 0, "", fmt.Errorf("unexpected token type %q", claims.TokenType)
	}
	uid, err := strconv.ParseUint(claims.Subject, 10, 32)
	if err != nil {
		return 0, "", fmt.Errorf("subject: %w", err)
	}

	return uint(uid), claims.Username, nil
}

// bearerFromAuthorization returns the token from a standard Authorization: Bearer header.
func bearerFromAuthorization(c *fiber.Ctx) (string, error) {
	h := strings.TrimSpace(c.Get("Authorization"))
	if h == "" {
		return "", fmt.Errorf("missing authorization header")
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", fmt.Errorf("authorization must be Bearer token")
	}
	tok := strings.TrimSpace(parts[1])
	if tok == "" {
		return "", fmt.Errorf("empty bearer token")
	}

	return tok, nil
}
