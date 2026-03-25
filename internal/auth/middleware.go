package auth

import (
	"strings"

	"revise/pkg/jwt"

	"github.com/gofiber/fiber/v2"
)

func AuthMiddleware(ts *jwt.TokenService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "missimg token (x-x)",
			})
		}

		parts := strings.Split(header, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid token format (x-x)",
			})
		}

		calims, err := ts.Validate(parts[1])
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "401 (x-x)",
			})
		}

		c.Locals("user_id", calims["sub"])
		c.Locals("role", calims["role"])

		return c.Next()
	}
}
