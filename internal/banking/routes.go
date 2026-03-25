package banking

import (
	"revise/internal/auth"
	"revise/pkg/jwt"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App, h *Handler, ts *jwt.TokenService) {
	bankGroup := app.Group("/banking", auth.AuthMiddleware(ts))

	bankGroup.Post("/account", h.CreateAccount)
	bankGroup.Post("/card", h.IssueCard)
	bankGroup.Post("/transfer", h.Transfer)
	bankGroup.Get("/profile", h.GetProfile)
}
