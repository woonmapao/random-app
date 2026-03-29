package handler

import (
	"github.com/gofiber/fiber/v2"
)

// TemplateHandler renders HTML pages (IT 02-1, IT 02-2, IT 02-3).
type TemplateHandler struct{}

// NewTemplateHandler creates a template handler.
func NewTemplateHandler() *TemplateHandler {
	return &TemplateHandler{}
}

// Index serves the login page (IT 02-1).
func (h *TemplateHandler) Index(c *fiber.Ctx) error {
	return c.Render("index", fiber.Map{})
}

// RegisterPage serves the registration form (IT 02-2).
func (h *TemplateHandler) RegisterPage(c *fiber.Ctx) error {
	return c.Render("register", fiber.Map{})
}

// Dashboard serves the dashboard shell (IT 02-3). The access token is sent on GET /api/me via JavaScript.
func (h *TemplateHandler) Dashboard(c *fiber.Ctx) error {
	return c.Render("dashboard", fiber.Map{})
}
