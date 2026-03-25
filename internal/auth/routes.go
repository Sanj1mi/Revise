package auth

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(app *fiber.App, h *Handler) {
	authGroup := app.Group("/auth")

	authGroup.Post("/sign-up", h.SignUp)
	authGroup.Post("/sign-in", h.SignIn)
}
