package markerHttpHandler

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/SoySergo/backend/internal/errors"
	markerDomain "github.com/SoySergo/backend/internal/modules/markers/domain"
	markerService "github.com/SoySergo/backend/internal/modules/markers/service"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type MarkerHandler struct {
	service *markerService.MarkerService
	logger  *zap.Logger
}

type CreateMarkerRequest struct {
	ResidentEstateID uint64                  `json:"resident_estate_id" validate:"required"`
	Type             markerDomain.MarkerType `json:"type,omitempty" validate:"omitempty,oneof=view like dislike all"`
}

type UpdateMarkerRequest struct {
	Type markerDomain.MarkerType `json:"type" validate:"required,oneof=view like dislike all"`
}

func NewMarkerHandler(service *markerService.MarkerService, logger *zap.Logger) *MarkerHandler {
	return &MarkerHandler{
		service: service,
		logger:  logger,
	}
}

// CreateMarker создает или обновляет маркер
func (h *MarkerHandler) CreateMarker(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)

	var req CreateMarkerRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Error("failed to parse request body", zap.Error(err))
		return errors.NewBadRequestError(err, "Invalid request body")
	}

	if req.Type == "" {
		req.Type = markerDomain.MarkerTypeView
	}

	if err := req.Type.ValidateType(); err != nil {
		return err
	}

	err := h.service.CreateOrUpdateMarker(c.Context(), userID, req.ResidentEstateID, req.Type)
	if err != nil {
		h.logger.Error("failed to create marker", zap.Error(err))
		return err
	}

	h.logger.Info("marker created/updated successfully",
		zap.Int("user_id", userID),
		zap.Uint64("estate_id", req.ResidentEstateID))

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "маркер успешно создан",
	})
}

// UpdateMarker обновляет тип маркера
func (h *MarkerHandler) UpdateMarker(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)

	estateID, err := strconv.Atoi(c.Params("estate_id"))
	if err != nil {
		return errors.NewBadRequestError(err, "invalid marker ID")
	}

	var req UpdateMarkerRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Error("failed to parse request body", zap.Error(err))
		return errors.NewBadRequestError(err, "Invalid request body")
	}

	if err := req.Type.ValidateType(); err != nil {
		return err
	}

	err = h.service.UpdateMarkerType(c.Context(), userID, uint64(estateID), req.Type)
	if err != nil {
		h.logger.Error("failed to update marker", zap.Error(err))
		return err
	}

	h.logger.Info("marker updated successfully",
		zap.Int("user_id", userID),
		zap.Int("estate_id", estateID))

	return c.JSON(fiber.Map{
		"message": "тип маркера успешно обновлен",
	})
}

// GetUserMarkers получает маркеры пользователя
func (h *MarkerHandler) GetUserMarkers(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)

	markers, err := h.service.GetMarkersByUserID(c.Context(), userID)
	if err != nil {
		h.logger.Error("failed to get user markers", zap.Error(err))
		return err
	}

	return c.JSON(fiber.Map{
		"data":  markers,
		"count": len(markers),
	})
}

// GetMarkersByEstates получает маркеры по ID объектов недвижимости
func (h *MarkerHandler) GetMarkersByEstates(c *fiber.Ctx) error {
	estateIDsStr := c.Query("estate_ids")
	if estateIDsStr == "" {
		return errors.NewBadRequestError(
			fmt.Errorf("ERROR PARSE QUERY"),
			"estate ids required")
	}

	estateIDStrings := strings.Split(estateIDsStr, ",")
	estateIDs := make([]uint64, 0, len(estateIDStrings))

	for _, idStr := range estateIDStrings {
		id, err := strconv.Atoi(strings.TrimSpace(idStr))
		if err != nil {
			return errors.NewBadRequestError(err, "Invalid format ids")
		}
		estateIDs = append(estateIDs, uint64(id))
	}

	markers, err := h.service.GetMarkersByEstateIDs(c.Context(), estateIDs)
	if err != nil {
		h.logger.Error("failed to get markers by estates", zap.Error(err))
		return err
	}

	return c.JSON(fiber.Map{
		"data":  markers,
		"count": len(markers),
	})
}

// GetMarkersByUsers получает маркеры по ID пользователей
func (h *MarkerHandler) GetMarkersByUsers(c *fiber.Ctx) error {
	userIDsStr := c.Query("user_ids")
	if userIDsStr == "" {
		return errors.NewBadRequestError(
			fmt.Errorf("ERROR PARSE QUERY"),
			"User ids required")
	}

	userIDStrings := strings.Split(userIDsStr, ",")
	userIDs := make([]int, 0, len(userIDStrings))

	for _, idStr := range userIDStrings {
		id, err := strconv.Atoi(strings.TrimSpace(idStr))
		if err != nil {
			return errors.NewBadRequestError(err, "error format user id")
		}
		userIDs = append(userIDs, id)
	}

	markers, err := h.service.GetMarkersByUserIDs(c.Context(), userIDs)
	if err != nil {
		h.logger.Error("failed to get markers by users", zap.Error(err))
		return err
	}

	return c.JSON(fiber.Map{
		"data":  markers,
		"count": len(markers),
	})
}
