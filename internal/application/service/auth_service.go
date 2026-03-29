// Package service provides business logic
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/woonmapao/random-app/internal/domain/entity"
	"github.com/woonmapao/random-app/internal/domain/repository"
	"github.com/woonmapao/random-app/internal/ports"
)

const (
	bcryptCost     = 12
	minPasswordLen = 8
	maxUsernameLen = 64
	minUsernameLen = 3
)

var (
	ErrUserExists         = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
	ErrValidation         = errors.New("validation failed")
)

type AuthService struct {
	users  repository.UserRepository
	tokens ports.TokenManager
}

func NewAuthService(
	users repository.UserRepository,
	tokens ports.TokenManager,
) *AuthService {
	return &AuthService{
		users,
		tokens,
	}
}

var _ ports.AuthService = (*AuthService)(nil)

// Register creates a new user
func (s *AuthService) Register(ctx context.Context, username, password string) error {
	username = strings.TrimSpace(username)
	if err := validateUsername(username); err != nil {
		return err
	}
	if err := validatePassword(password); err != nil {
		return err
	}

	if _, err := s.users.GetByUsername(ctx, username); err == nil {
		return fmt.Errorf("%w", ErrUserExists)
	} else if !errors.Is(err, repository.ErrNotFound) {
		return fmt.Errorf("check user: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	u := &entity.User{
		Username:     username,
		PasswordHash: string(hash),
	}
	if err := s.users.Create(ctx, u); err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

// Login verifies credentials and returns a new JWT pair
func (s *AuthService) Login(ctx context.Context, username, password string) (string, string, error) {
	username = strings.TrimSpace(username)
	u, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", "", fmt.Errorf("%w", ErrInvalidCredentials)
		}
		return "", "", fmt.Errorf("get user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", "", fmt.Errorf("%w", ErrInvalidCredentials)
	}

	access, refresh, err := s.tokens.IssuePair(u.ID, u.Username)
	if err != nil {
		return "", "", fmt.Errorf("issue tokens: %w", err)
	}

	return access, refresh, nil
}

// Refresh validates a refresh token and returns a new JWT pair
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (string, string, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return "", "", fmt.Errorf("%w", ErrInvalidToken)
	}

	userID, username, err := s.tokens.ParseRefreshToken(refreshToken)
	if err != nil {
		return "", "", fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}

	// Ensure user still exists (account deletion cases)
	u, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", "", fmt.Errorf("%w", ErrInvalidToken)
		}
		return "", "", fmt.Errorf("get user: %w", err)
	}
	if u.ID != userID {
		return "", "", fmt.Errorf("%w", ErrInvalidToken)
	}

	access, refresh, err := s.tokens.IssuePair(u.ID, u.Username)
	if err != nil {
		return "", "", fmt.Errorf("issue tokens: %w", err)
	}

	return access, refresh, nil
}

func validateUsername(username string) error {
	u := strings.TrimSpace(username)
	if u == "" {
		return fmt.Errorf("%w: username is required", ErrValidation)
	}
	if utf8.RuneCountInString(u) < minUsernameLen {
		return fmt.Errorf("%w: username too short", ErrValidation)
	}
	if utf8.RuneCountInString(u) > maxUsernameLen {
		return fmt.Errorf("%w: username too long", ErrValidation)
	}
	return nil
}

func validatePassword(password string) error {
	if utf8.RuneCountInString(password) < minPasswordLen {
		return fmt.Errorf("%w: password must be at least %d characters", ErrValidation, minPasswordLen)
	}
	return nil
}
