package autoSearchHttpHandler

import (
	"fmt"
	"strconv"

	"github.com/SoySergo/backend/internal/errors"
	autoSearchDomain "github.com/SoySergo/backend/internal/modules/autosearch/domain"
	autoSearchDomainService "github.com/SoySergo/backend/internal/modules/autosearch/domain/service"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// GetUserSettings(ctx context.Context, settingsID, userID int, isActive *bool) (autoSearchDomain.UserSettings, error)
// GetUserSettingsList(ctx context.Context, userID int, isActive *bool) ([]autoSearchDomain.UserSettings, error)
// CreateSettings(ctx context.Context, settings autoSearchDomain.UserSettings) (autoSearchDomain.UserSettings, error)
// UpdateSettings(ctx context.Context, settings autoSearchDomain.UserSettings) (autoSearchDomain.UserSettings, error)
// DeleteSettings(ctx context.Context, id, userID int) error

type AutoSearchSettingsHandler struct {
	service autoSearchDomainService.SettingsService
	logger  *zap.Logger
}

func NewAutoSearchSettingsHandler(logger *zap.Logger, service autoSearchDomainService.SettingsService) *AutoSearchSettingsHandler {
	return &AutoSearchSettingsHandler{
		service: service,
		logger:  logger,
	}
}

func (h *AutoSearchSettingsHandler) GetUserSettings(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)

	settingsIDstr := c.Params("id")
	settingsID, err := strconv.Atoi(settingsIDstr)
	if err != nil {
		return errors.NewBadRequestError(err, "Invalid settings ID")
	}

	result, err := h.service.GetUserSettings(c.UserContext(), settingsID, userID)
	if err != nil {
		return err
	}

	return c.JSON(result)

}

func (h *AutoSearchSettingsHandler) GetUserSettingsList(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)

	var isActive *bool

	queryStr := c.Query("active")

	switch queryStr {
	case "true":
		val := true
		isActive = &val
	case "false":
		val := false
		isActive = &val
	default:
		isActive = nil
	}

	result, err := h.service.GetUserSettingsList(c.UserContext(), userID, isActive)
	if err != nil {
		return err
	}

	return c.JSON(result)

}

func (h *AutoSearchSettingsHandler) CreateSettings(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)

	var body autoSearchDomain.UserSettings
	err := c.BodyParser(&body)
	if err != nil {
		return errors.NewBadRequestError(err, "Invalid body")
	}

	if err = body.Validate(); err != nil {
		return err
	}

	body.UserID = userID

	if body.Lang == "" {
		body.Lang = "es"
	}

	result, err := h.service.CreateSettings(c.UserContext(), body)
	if err != nil {
		return err
	}

	return c.JSON(result)

}

func (h *AutoSearchSettingsHandler) UpdateSettings(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)
	settingsIDstr := c.Params("id")
	settingsID, err := strconv.Atoi(settingsIDstr)
	if err != nil {
		return errors.NewBadRequestError(err, "Invalid ID")
	}

	var body autoSearchDomain.UserSettingsUpdate
	err = c.BodyParser(&body)
	if err != nil {
		return errors.NewBadRequestError(err, "Invalid body")
	}

	if err = body.IsEmptyUpdate(); err != nil {
		return err
	}

	result, err := h.service.UpdateSettings(c.UserContext(), settingsID, userID, body)
	if err != nil {
		return err
	}

	return c.JSON(result)

}

func (h *AutoSearchSettingsHandler) DeleteSettings(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)

	settingsIDstr := c.Params("id")
	if settingsIDstr == "" {
		return errors.NewBadRequestError(fmt.Errorf("ID requered"), "Settings ID requered")
	}
	settingID, err := strconv.Atoi(settingsIDstr)
	if err != nil {
		return errors.NewBadRequestError(err, "Invalied settings ID")
	}

	err = h.service.DeleteSettings(c.UserContext(), settingID, userID)
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success deleted",
	})

}
