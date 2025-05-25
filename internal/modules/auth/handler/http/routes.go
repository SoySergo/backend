package authHttpHandler

import (
	authMiddleware "github.com/SoySergo/backend/internal/modules/auth/middleware"
	"github.com/gofiber/fiber/v2"
)

func (h *AuthHandler) RegisterRoutes(authMiddleware *authMiddleware.AuthMiddleware) {
	api := h.app.Group("/api/v1")

	// Публичные роуты
	auth := api.Group("/auth")
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
	auth.Post("/refresh", h.RefreshToken)

	// Social auth роуты
	social := auth.Group("/social")
	social.Get("/google", h.GoogleAuth)
	social.Get("/facebook", h.FacebookAuth)

	// Защищенные роуты
	protected := auth.Group("", authMiddleware.AuthRequired())
	protected.Post("/logout", h.Logout)
	protected.Get("/me", h.GetCurrentUser)
}

// Добавляем метод для получения текущего пользователя
// (Тестовый тут лежит для примера защищенного роута)
func (h *AuthHandler) GetCurrentUser(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)

	user, err := h.authService.GetUserByID(c.Context(), userID)
	if err != nil {
		return h.app.ErrorHandler(c, err)
	}

	return c.JSON(user)
}
