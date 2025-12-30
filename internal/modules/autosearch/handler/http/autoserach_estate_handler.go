package autoSearchHttpHandler

import (
	"github.com/SoySergo/backend/internal/errors"
	autoSearchDomainDTO "github.com/SoySergo/backend/internal/modules/autosearch/domain/dto"
	autoSearchDomainService "github.com/SoySergo/backend/internal/modules/autosearch/domain/service"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type AutoSearchEstateHandler struct {
	logger  *zap.Logger
	service autoSearchDomainService.AutoSearchService
}

func NewAutoSearchEstateHandler(
	logger *zap.Logger,
	service autoSearchDomainService.AutoSearchService,
) *AutoSearchEstateHandler {
	return &AutoSearchEstateHandler{
		logger:  logger,
		service: service,
	}
}

func (h *AutoSearchEstateHandler) GetAutoSearchList(c *fiber.Ctx) error {

	userID := c.Locals("user_id").(int)

	var query autoSearchDomainDTO.AutoSearchQueryParams

	if err := c.QueryParser(&query); err != nil {
		return errors.NewValidationError(err, "Invalid query")
	}

	res, err := h.service.AutoSearchListing(c.UserContext(), query, userID)
	if err != nil {
		return err
	}

	return c.JSON(res)
}
