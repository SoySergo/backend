package residentEstateHttpHandler

import (
	"context"
	"strconv"

	"github.com/SoySergo/backend/internal/errors"
	filterDTO "github.com/SoySergo/backend/internal/modules/filter/domain/dto"
	residentEstateDto "github.com/SoySergo/backend/internal/modules/resident_estate/domain/dto"
	residentEstateDomainService "github.com/SoySergo/backend/internal/modules/resident_estate/domain/service"
	"github.com/SoySergo/backend/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type ResidentEstateHandler struct {
	logger    *zap.Logger
	validator *validator.Validate
	service   residentEstateDomainService.ResidentEstateService
}

func NewResidentEstateHandler(
	logger *zap.Logger,
	validator *validator.Validate,
	service residentEstateDomainService.ResidentEstateService) *ResidentEstateHandler {
	return &ResidentEstateHandler{
		logger:    logger,
		validator: validator,
		service:   service,
	}
}

func (h *ResidentEstateHandler) HandleParse(c *fiber.Ctx) error {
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
	// ctx := c.UserContext()

	h.logger.Debug("Успешно принято объектов недвижимости", zap.Int("data_len", len(input)))

	// h.service.ProcessData(ctx, input)
	go h.service.ProcessData(context.Background(), input)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Данные успешно обработаны",
	})
}

func (h *ResidentEstateHandler) Listing(c *fiber.Ctx) error {

	var filterQuery filterDTO.ResidentEstateFilterQuery
	userID := c.Locals("user_id")
	if userID == nil {
		userID = 0
	}

	if err := c.QueryParser(&filterQuery); err != nil {
		return errors.NewBadRequestError(err, "invalid query params")
	}

	if err := filterQuery.Validate(); err != nil {
		return err
	}

	result, err := h.service.Listing(c.Context(), filterQuery, userID.(int))
	if err != nil {
		return err
	}

	return c.JSON(result)
}

func (h *ResidentEstateHandler) ListingForTile(c *fiber.Ctx) error {

	var filterQuery filterDTO.ResidentEstateFilterQuery

	// Получаем параметры ZXY из URL
	zStr := c.Params("z")
	xStr := c.Params("x")
	yStr := c.Params("y")

	// Конвертируем строки в числа
	z, err := strconv.Atoi(zStr)
	if err != nil {
		return errors.NewBadRequestError(err, "invalid zoom parameter")
	}

	x, err := strconv.Atoi(xStr)
	if err != nil {
		return errors.NewBadRequestError(err, "invalid x parameter")
	}

	y, err := strconv.Atoi(yStr)
	if err != nil {
		return errors.NewBadRequestError(err, "invalid y parameter")
	}

	// Валидация параметров тайла
	if z < 0 || z > 22 {
		return errors.NewBadRequestError(nil, "zoom level must be between 0 and 22")
	}

	maxCoord := 1 << z // 2^z
	if x < 0 || x >= maxCoord || y < 0 || y >= maxCoord {
		return errors.NewBadRequestError(nil, "invalid tile coordinates for zoom level")
	}

	// Получаем user_id из контекста (если есть)
	userID := 0
	if uid := c.Locals("user_id"); uid != nil {
		if id, ok := uid.(int); ok {
			userID = id
		}
	}

	if err := c.QueryParser(&filterQuery); err != nil {
		return errors.NewBadRequestError(err, "invalid query params")
	}

	if err := filterQuery.Validate(); err != nil {
		return err
	}

	// Вызываем сервис для получения данных тайла
	pbfData, err := h.service.ListingForTile(c.Context(), filterQuery, z, x, y, userID)
	if err != nil {
		return err
	}

	// Устанавливаем правильные заголовки для PBF
	c.Set("Content-Type", "application/x-protobuf")
	// c.Set("Content-Encoding", "gzip") // если данные сжаты
	c.Set("Access-Control-Allow-Origin", "*")
	// c.Set("Cache-Control", "public, max-age=3600") // кешируем на час

	// Возвращаем бинарные данные PBF
	return c.Send(pbfData)
}

func (h *ResidentEstateHandler) GetCount(c *fiber.Ctx) error {
	var filterQuery filterDTO.ResidentEstateFilterQuery
	userID := c.Locals("user_id")
	if userID == nil {
		userID = 0
	}

	if err := c.QueryParser(&filterQuery); err != nil {
		return errors.NewBadRequestError(err, "invalid query params")
	}

	if err := filterQuery.Validate(); err != nil {
		h.logger.Debug("Error validate")
		return err
	}

	h.logger.Debug("get service")
	count, err := h.service.GetCount(c.Context(), filterQuery, userID.(int))
	if err != nil {
		return err
	}

	return c.JSON(count)
}

func (h *ResidentEstateHandler) GetResidentEstateDetails(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return errors.NewBadRequestError(err, "Invalid ID")
	}

	langStr := c.Query("lang")
	lang := utils.NormalizeAndValidateLanguage(langStr)

	h.logger.Debug("start")
	result, err := h.service.GetResidentEstateDetails(c.Context(), id, lang)
	if err != nil {
		return err
	}

	return c.JSON(result)

}

// описание / получить номер собственника
func (h *ResidentEstateHandler) SaveDescription(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return errors.NewBadRequestError(err, "Invalid ID")
	}
	langStr := c.Params("lang")
	if err := utils.ValidateLanguage(langStr); err != nil {
		return errors.NewBadRequestError(err, "Invalid Language")
	}

	lang := utils.NormalizeAndValidateLanguage(langStr)

	type bodyS struct {
		Description *string `json:"description"`
	}

	var body bodyS
	if err := c.BodyParser(&body); err != nil {
		return errors.NewBadRequestError(err, "invalid body")
	}

	if *body.Description == "" {
		return errors.NewBadRequestError(err, "description requiered")
	}

	h.logger.Debug("start")
	err = h.service.CreateDescription(c.UserContext(), id, lang, body.Description)
	if err != nil {
		return err
	}

	return c.JSON("ok")

}
