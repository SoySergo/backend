package userHttpHandler

import (
	"strconv"

	"github.com/SoySergo/backend/internal/errors"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	"github.com/gofiber/fiber/v2"
)

type OwnerHandler struct {
	app          *fiber.App
	ownerService userDomain.OwnerService
}

func NewOwnerHttpHandler(app *fiber.App, ownerService userDomain.OwnerService) *OwnerHandler {
	return &OwnerHandler{app: app, ownerService: ownerService}
}

func (h *OwnerHandler) GetPhone(c *fiber.Ctx) error {
	ownerIDStr := c.Params("id")
	ownerID, err := strconv.Atoi(ownerIDStr)
	if err != nil {
		return errors.NewBadRequestError(err, "invalid owner ID")
	}

	phone, err := h.ownerService.GetPhone(c.UserContext(), ownerID)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"phone": phone,
	})
}
