// Package handler contains HTTP adapters (Fiber) for HTML and authentication endpoints.
package handler

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/woonmapao/random-app/internal/application/service"
	"github.com/woonmapao/random-app/internal/ports"
)

type AuthHandler struct {
	auth ports.AuthService
}

func NewAuthHandler(
	auth ports.AuthService,
) *AuthHandler {
	return &AuthHandler{
		auth,
	}
}

type apiRegisterRequest struct {
	Username        string `json:"username"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

// APIRegister handles POST /api/register (JSON)
func (h *AuthHandler) APIRegister(c *fiber.Ctx) error {
	ctx := c.UserContext()

	var req apiRegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"error": "invalid json body"})
	}

	if req.Password != req.ConfirmPassword {
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"error": "password and confirm_password do not match"})
	}

	err := h.auth.Register(ctx, req.Username, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrUserExists) {
			return c.Status(fiber.StatusConflict).
				JSON(fiber.Map{"error": "user already exists"})
		}
		if errors.Is(err, service.ErrValidation) {
			return c.Status(fiber.StatusBadRequest).
				JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{"error": "registration failed"})
	}

	username := strings.TrimSpace(req.Username)

	return c.Status(fiber.StatusCreated).
		JSON(fiber.Map{"username": username})
}

type apiLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// APILogin handles POST /api/login (JSON). Returns access and refresh tokens in the response body.
func (h *AuthHandler) APILogin(c *fiber.Ctx) error {
	ctx := c.UserContext()

	var req apiLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"error": "invalid json body"})
	}

	access, refresh, err := h.auth.Login(ctx, req.Username, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			return c.Status(fiber.StatusUnauthorized).
				JSON(fiber.Map{"error": "invalid credentials"})
		}
		return c.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{"error": "login failed"})
	}

	return c.Status(fiber.StatusOK).
		JSON(fiber.Map{
			"access_token":  access,
			"refresh_token": refresh,
		})
}

type apiRefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// Refresh handles POST /api/refresh with refresh_token in the JSON body.
func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	ctx := c.UserContext()

	var req apiRefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"error": "invalid json body"})
	}

	if strings.TrimSpace(req.RefreshToken) == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(fiber.Map{"error": "missing refresh_token"})
	}

	access, newRefresh, err := h.auth.Refresh(ctx, req.RefreshToken)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).
			JSON(fiber.Map{"error": "invalid refresh token"})
	}

	return c.Status(fiber.StatusOK).
		JSON(fiber.Map{
			"ok":            true,
			"access_token":  access,
			"refresh_token": newRefresh,
		})
}

// Me returns the authenticated username
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	username, _ := c.Locals("username").(string)
	return c.Status(fiber.StatusOK).
		JSON(fiber.Map{"username": username})
}
