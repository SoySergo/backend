package middlewares

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func ContextInjector() fiber.Handler {
	return func(c *fiber.Ctx) error {

		requestID := uuid.New().String()
		// Установим значения в контекст запроса
		c.Locals("request_id", requestID)

		return c.Next()
	}
}
