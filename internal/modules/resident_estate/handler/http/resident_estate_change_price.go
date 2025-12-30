package residentEstateHttpHandler

import (
	"github.com/SoySergo/backend/internal/errors"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func (h *ResidentEstateHandler) ChangePrice(c *fiber.Ctx) error {
	type body struct {
		ID    uint64 `query:"id"`
		Price int    `query:"price"`
	}

	var req body

	if err := c.BodyParser(&req); err != nil {
		h.logger.Error("failed to parse request body", zap.Error(err))
		return errors.NewBadRequestError(err, "Invalid request body")
	}

	if err := h.service.ChangePrice(c.UserContext(), req.ID, req.Price); err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Цена успешно обновлена",
	})

}
