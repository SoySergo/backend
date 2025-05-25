package userHttpHandler

import authMiddleware "github.com/SoySergo/backend/internal/modules/auth/middleware"

func (h *UserHandler) RegisterRoutes(authMdw *authMiddleware.AuthMiddleware) {
	api := h.app.Group("/api/v1")

	users := api.Group("/users")

	// Публичные роуты
	// users.Get("/", h.GetUsers) // Список пользователей (публичный)

	// Защищенные роуты - требуют авторизации
	protected := users.Group("", authMdw.AuthRequired())
	protected.Get("/profile", h.GetProfile)    // Получить свой профиль
	protected.Put("/profile", h.UpdateProfile) // Обновить свой профиль

	// Админские роуты
	admin := users.Group("", authMdw.AuthRequired(), authMdw.AdminOnly())
	admin.Get("/:id", h.GetUserByID) // Получить пользователя по ID
	// admin.Put("/:id", h.UpdateUser)                            // Обновить пользователя
	// admin.Delete("/:id", h.DeleteUser)                         // Удалить пользователя
	// admin.Get("/:id/social-accounts", h.GetUserSocialAccounts) // Получить соц. аккаунты пользователя
}
