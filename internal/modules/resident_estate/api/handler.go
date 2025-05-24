package api

import (
	residentEstateDto "github.com/SoySergo/backend/internal/modules/resident_estate/api/dto"
	"github.com/SoySergo/backend/internal/modules/resident_estate/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type ParseHandler struct {
	logger    *zap.Logger
	validator *validator.Validate
	service   service.ParseResidentEstateService
}

func NewParseHandler(
	logger *zap.Logger,
	validator *validator.Validate,
	service service.ParseResidentEstateService) *ParseHandler {
	return &ParseHandler{
		logger:    logger,
		validator: validator,
		service:   service,
	}
}

func (h *ParseHandler) HandleParse(c *fiber.Ctx) error {
	var input []residentEstateDto.ResidentEstateInputFromParse
	h.logger.Debug("Post")

	if err := c.BodyParser(&input); err != nil {
		h.logger.Error("Ошибка парсинга тела запроса", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Неверный формат запроса",
		})
	}

	for _, item := range input {
		if err := h.validator.Struct(item); err != nil {
			h.logger.Warn("Ошибка валидации элемента", zap.Error(err))
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "Ошибка валидации элемента",
			})
		}
	}

	// Получаем context из fiber
	ctx := c.UserContext()

	h.logger.Debug("Успешно принято объектов недвижимости", zap.Int("data_len", len(input)))

	h.service.ProcessData(ctx, input)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Данные успешно обработаны",
	})
}
