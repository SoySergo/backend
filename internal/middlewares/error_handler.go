package middlewares

import (
	"fmt"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// func ErrorHandler(log *zap.Logger) fiber.ErrorHandler {
// 	return func(c *fiber.Ctx, err error) error {
// 		appErr, ok := err.(*errors.AppError)
// 		if !ok {
// 			// Логируем неожиданные ошибки
// 			log.Error("Необработанная ошибка", zap.String("path", c.Path()), zap.Error(err))

// 			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 				"success": false,
// 				"error": fiber.Map{
// 					"code":    "INTERNAL_ERROR",
// 					"message": "Внутренняя ошибка сервера",
// 				},
// 			})
// 		}

// 		// Логируем и обрабатываем AppError
// 		log.Warn("Обработанная ошибка",
// 			zap.String("type", string(appErr.Type)),
// 			zap.String("message", appErr.Message),
// 			zap.String("path", c.Path()),
// 			zap.Error(appErr.Err),
// 		)

// 		return c.Status(statusCodeByType(appErr.Type)).JSON(fiber.Map{
// 			"success": false,
// 			"error": fiber.Map{
// 				"code":    string(appErr.Type),
// 				"message": appErr.Message,
// 				"details": appErr.Details,
// 			},
// 		})
// 	}
// }

// func statusCodeByType(t errors.ErrorType) int {
// 	switch t {
// 	case errors.ErrorTypeBadRequest, errors.ErrorTypeValidation:
// 		return fiber.StatusBadRequest
// 	case errors.ErrorTypeUnauthorized:
// 		return fiber.StatusUnauthorized
// 	case errors.ErrorTypeForbidden:
// 		return fiber.StatusForbidden
// 	case errors.ErrorTypeNotFound:
// 		return fiber.StatusNotFound
// 	default:
// 		return fiber.StatusInternalServerError
// 	}
// }

func ErrorHandler(log *zap.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		// Проверяем, является ли ошибка нашей AppError
		var appErr *errors.AppError

		requestID := fmt.Sprintf("%v", c.Locals("request_id"))
		userID := fmt.Sprintf("%v", c.Locals("user_id"))

		// 404: Роут не найден
		if errors.Is(err, fiber.ErrNotFound) || errors.Is(err, fiber.ErrMethodNotAllowed) {
			log.Warn("Route not found",
				zap.String("path", c.Path()),
				zap.String("method", c.Method()),
				zap.String("requestID", requestID),
				zap.String("userID", userID),
			)
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "NOT_FOUND",
					"message": "Route not found",
					"details": nil,
				},
			})
		}
		if !errors.As(err, &appErr) {
			// Логируем неожиданные ошибки
			log.Error("Необработанная ошибка",
				zap.String("path", c.Path()),
				zap.String("method", c.Method()),
				zap.String("requestID", c.Locals("request_id").(string)),
				zap.String("userID", fmt.Sprintf("%v", c.Locals("user_id"))),
				zap.Error(err),
			)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "INTERNAL_ERROR",
					"message": "Внутренняя ошибка сервера",
					"details": nil,
				},
			})
		}

		// Логируем и обрабатываем AppError
		logLevel := zap.WarnLevel
		if appErr.Type == errors.ErrorTypeInternal {
			logLevel = zap.ErrorLevel
		}

		log.Log(logLevel, "Обработанная ошибка",
			zap.String("type", string(appErr.Type)),
			zap.String("message", appErr.Message),
			zap.String("path", c.Path()),
			zap.String("method", c.Method()),
			zap.String("function", appErr.Function),
			zap.Int("line", appErr.Line),
			zap.String("requestID", c.Locals("request_id").(string)),
			zap.String("userID", fmt.Sprintf("%v", c.Locals("user_id"))),
			zap.Any("details", appErr.Details),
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
	case errors.ErrorTypeExternal:
		return fiber.StatusBadGateway
	default:
		return fiber.StatusInternalServerError
	}
}
