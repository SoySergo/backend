package userHttpHandler

import (
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	app         *fiber.App
	userService userDomain.UserService
}

func NewUserHttpHandler(app *fiber.App, userService userDomain.UserService) *UserHandler {
	return &UserHandler{app: app, userService: userService}
}

// Пример защищенных методов
func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)

	// Получить профиль текущего пользователя
	// ...

	return c.JSON(fiber.Map{"user_id": userID})
}

func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)
	userEmail := c.Locals("user_email").(string)

	// Обновить профиль текущего пользователя
	// ...

	return c.JSON(fiber.Map{
		"user_id": userID,
		"email":   userEmail,
		"message": "Profile updated successfully",
	})
}

func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	// Только админы могут получать информацию о других пользователях
	userRole := c.Locals("user_role").(string)
	// userRole уже проверен middleware, здесь он будет "admin"

	userID := c.Params("id")

	// Получить пользователя по ID
	// ...

	return c.JSON(fiber.Map{
		"admin_role":     userRole,
		"target_user_id": userID,
	})
}
