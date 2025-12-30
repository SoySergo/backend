package middlewares

import (
	"strings"

	"github.com/SoySergo/backend/internal/errors"
	authDomain "github.com/SoySergo/backend/internal/modules/auth/domain"
	jwtUtils "github.com/SoySergo/backend/internal/utils/jwt_utils"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type AuthMiddleware struct {
	jwtService jwtUtils.JWTService
	logger     *zap.Logger
}

func NewAuthMiddleware(jwtService jwtUtils.JWTService, logger *zap.Logger) *AuthMiddleware {
	return &AuthMiddleware{
		jwtService: jwtService,
		logger:     logger,
	}
}

// AuthRequired проверяет наличие и валидность JWT токена
func (m *AuthMiddleware) AuthRequired() fiber.Handler {
	return func(c *fiber.Ctx) error {

		// Уже распарсено? Продолжаем
		if id, ok := c.Locals("user_id").(string); ok {
			m.logger.Debug("AuthRequired middleware", zap.String("Detected user_id", id))
			return c.Next()
		}

		authHeader := c.Get("Authorization")
		if authHeader == "" {
			m.logger.Warn("Missing authorization header")
			return errors.NewUnauthorizedError(nil, "Authorization header required")
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			m.logger.Warn("Invalid authorization header format")
			return errors.NewUnauthorizedError(nil, "Invalid authorization header format")
		}

		token := tokenParts[1]
		claims, err := m.jwtService.ValidateAccessToken(token)
		if err != nil {
			m.logger.Warn("Invalid access token", zap.Error(err))
			return errors.NewUnauthorizedError(err, "Invalid access token")
		}

		// Сохраняем данные пользователя в контексте
		c.Locals("user_id", claims.UserID)
		c.Locals("user_email", claims.Email)
		c.Locals("user_role", claims.Role)
		m.logger.Debug("AuthRequired middleware", zap.Int("user_id", claims.UserID))

		return c.Next()
	}
}

// RequireRole проверяет, что пользователь имеет требуемую роль
func (m *AuthMiddleware) RequireRole(requiredRole string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole, ok := c.Locals("user_role").(string)
		if !ok {
			m.logger.Error("User role not found in context")
			return errors.NewInternalError(nil, "User role not found")
		}

		if userRole != requiredRole {
			m.logger.Warn("Insufficient permissions",
				zap.String("required_role", requiredRole),
				zap.String("user_role", userRole),
			)
			return errors.NewForbiddenError(nil, "Insufficient permissions")
		}

		return c.Next()
	}
}

// RequireRoles проверяет, что пользователь имеет одну из требуемых ролей
func (m *AuthMiddleware) RequireRoles(requiredRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole, ok := c.Locals("user_role").(string)
		if !ok {
			m.logger.Error("User role not found in context")
			return errors.NewInternalError(nil, "User role not found")
		}

		hasRole := false
		for _, role := range requiredRoles {
			if userRole == role {
				hasRole = true
				break
			}
		}

		if !hasRole {
			m.logger.Warn("Insufficient permissions",
				zap.Strings("required_roles", requiredRoles),
				zap.String("user_role", userRole),
			)
			return errors.NewForbiddenError(nil, "Insufficient permissions")
		}

		return c.Next()
	}
}

// AdminOnly проверяет, что пользователь является администратором
func (m *AuthMiddleware) AdminOnly() fiber.Handler {
	return m.RequireRole(authDomain.RoleAdmin)
}

// OptionalAuth - опциональная авторизация (не прерывает выполнение при отсутствии токена)
func (m *AuthMiddleware) OptionalAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Next()
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			return c.Next()
		}

		token := tokenParts[1]
		claims, err := m.jwtService.ValidateAccessToken(token)
		if err != nil {
			return c.Next()
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("user_email", claims.Email)
		c.Locals("user_role", claims.Role)
		m.logger.Debug("OptionalAuth",
			zap.Int("user_id", claims.UserID),
			zap.String("user_email", claims.Email),
			zap.String("user_role", claims.Role),
		)

		return c.Next()
	}
}
