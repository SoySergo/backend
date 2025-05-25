package middlewares

import (
	"github.com/SoySergo/backend/internal/errors"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func ErrorHandler(log *zap.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		appErr, ok := err.(*errors.AppError)
		if !ok {
			// Логируем неожиданные ошибки
			log.Error("Необработанная ошибка", zap.String("path", c.Path()), zap.Error(err))

			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "INTERNAL_ERROR",
					"message": "Внутренняя ошибка сервера",
				},
			})
		}

		// Логируем и обрабатываем AppError
		log.Warn("Обработанная ошибка",
			zap.String("type", string(appErr.Type)),
			zap.String("message", appErr.Message),
			zap.String("path", c.Path()),
			zap.Error(appErr.Err),
		)

		return c.Status(statusCodeByType(appErr.Type)).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    string(appErr.Type),
				"message": appErr.Message,
				"details": appErr.Details,
			},
		})
	}
}

func statusCodeByType(t errors.ErrorType) int {
	switch t {
	case errors.ErrorTypeBadRequest, errors.ErrorTypeValidation:
		return fiber.StatusBadRequest
	case errors.ErrorTypeUnauthorized:
		return fiber.StatusUnauthorized
	case errors.ErrorTypeForbidden:
		return fiber.StatusForbidden
	case errors.ErrorTypeNotFound:
		return fiber.StatusNotFound
	default:
		return fiber.StatusInternalServerError
	}
}
