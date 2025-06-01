package filterHttpHandler

import (
	"strconv"

	"github.com/SoySergo/backend/internal/errors"
	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
	filterDomainService "github.com/SoySergo/backend/internal/modules/filter/domain/service"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type FilterHandler struct {
	app               *fiber.App
	filterService     filterDomainService.FiltersResidentEstateService
	filterGeomService filterDomainService.FilterGeometryService
	logger            *zap.Logger
}

func NewFilterHandler(
	app *fiber.App,
	filterService filterDomainService.FiltersResidentEstateService,
	filterGeomService filterDomainService.FilterGeometryService,
	logger *zap.Logger) *FilterHandler {
	return &FilterHandler{
		app:               app,
		filterService:     filterService,
		filterGeomService: filterGeomService,
		logger:            logger,
	}
}

// @Summary Create filter
// @Description Create a new filter for user
// @Tags filters
// @Accept json
// @Produce json
// @Param filter body filterDomain.ResidentEstateFilter true "Filter data"
// @Success 201 {object} filterDomain.ResidentEstateFilter
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/filters [post]
func (h *FilterHandler) CreateFilter(c *fiber.Ctx) error {

	var filterFool filterDomain.ResidentEstateFiltersFool

	// var filter filterDomain.ResidentEstateFilter
	userID := c.Locals("user_id")
	filterFool.UserID = userID.(int)

	if err := c.BodyParser(&filterFool); err != nil {
		return errors.NewInternalError(err, "Failed to parse request body")
	}

	// Validate filter
	if err := filterFool.ValidateFilter(); err != nil {
		// h.logger.Warn("Validation failed for create filter", zap.Error(err))
		// Просто возвращаем ошибку, не вызываем ErrorHandler напрямую
		return err
	}

	result, err := h.filterService.CreateFilter(c.Context(), &filterFool)
	if err != nil {
		return err
	}

	return c.JSON(result)
}

// @Summary Get user filters
// @Description Get all filters for authenticated user
// @Tags filters
// @Produce json
// @Success 200 {array} filterDomain.ResidentEstateFilter
// @Failure 500 {object} map[string]string
// @Router /api/v1/filters [get]
func (h *FilterHandler) GetUserFilters(c *fiber.Ctx) error {
	userID := c.Locals("user_id")

	filters, err := h.filterService.GetFiltersByUserID(c.Context(), userID.(int))
	if err != nil {
		return err
	}

	return c.JSON(filters)
}

// @Summary Get filter by ID
// @Description Get specific filter by ID for authenticated user
// @Tags filters
// @Produce json
// @Param id path int true "Filter ID"
// @Success 200 {object} filterDomain.ResidentEstateFilter
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/filters/{id} [get]
func (h *FilterHandler) GetFilterByID(c *fiber.Ctx) error {
	filterID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return errors.NewBadRequestError(err, "Invalid filter ID")
	}

	userID := c.Locals("user_id")

	filter, err := h.filterService.GetFilterByID(c.Context(), userID.(int), int64(filterID))
	if err != nil {
		return err
	}

	return c.JSON(filter)
}

// @Summary Get last used filter
// @Description Get the most recently used filter for authenticated user
// @Tags filters
// @Produce json
// @Success 200 {object} filterDomain.ResidentEstateFilter
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/filters/last-used [get]
func (h *FilterHandler) GetLastUsedFilter(c *fiber.Ctx) error {
	userID := c.Locals("user_id")

	filter, err := h.filterService.GetLastUsedFilter(c.Context(), userID.(int))
	if err != nil {
		return err
	}

	return c.JSON(filter)
}

// @Summary Update filter
// @Description Update existing filter
// @Tags filters
// @Accept json
// @Produce json
// @Param id path int true "Filter ID"
// @Param filter body filterDomain.ResidentEstateFilter true "Filter data"
// @Success 200 {object} filterDomain.ResidentEstateFilter
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/filters/{id} [put]
func (h *FilterHandler) UpdateFilter(c *fiber.Ctx) error {
	filterID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return errors.NewBadRequestError(err, "Invalid filterID")
	}

	var fullFilter filterDomain.ResidentEstateFiltersFool

	if err := c.BodyParser(&fullFilter); err != nil {
		return errors.NewBadRequestError(err, "Invalid request body")
	}

	userID := c.Locals("user_id").(int)

	fullFilter.ID = int64(filterID)
	fullFilter.UserID = userID

	if fullFilter.IsEmptyUpdate() {
		return errors.NewBadRequestError(err, "No fields provided to update")
	}

	if err := fullFilter.ValidateFilter(); err != nil {
		return err
	}

	updatedFilter, err := h.filterService.UpdateFilter(c.Context(), &fullFilter)
	if err != nil {
		return err
	}

	return c.JSON(updatedFilter)
}

// @Summary Mark filter as used
// @Description Update the last_used timestamp for a filter
// @Tags filters
// @Param id path int true "Filter ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/filters/{id}/use [patch]
func (h *FilterHandler) MarkFilterAsUsed(c *fiber.Ctx) error {
	filterID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return errors.NewBadRequestError(err, "Invalid filter ID")
	}

	userID := c.Locals("user_id")

	err = h.filterService.MarkFilterAsUsed(c.Context(), userID.(int), int64(filterID))
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Filter marked as used successfully",
	})
}

// @Summary Delete filter
// @Description Delete filter by ID
// @Tags filters
// @Param id path int true "Filter ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/filters/{id} [delete]
func (h *FilterHandler) DeleteFilter(c *fiber.Ctx) error {
	filterID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return errors.NewBadRequestError(err, "Invalid filter ID")
	}

	userID := c.Locals("user_id")

	ctx := c.Context()
	err = h.filterService.DeleteFilter(ctx, int64(filterID), userID.(int))
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"id":      filterID,
		"message": "Filter deleted",
	})
}

// Geometry handlers

// @Summary Create filter geometry
// @Description Create geometry for a filter
// @Tags raw-geometry
// @Accept json
// @Produce json
// @Param geometry body filterDomain.FilterGeometry true "Geometry data"
// @Success 201 {object} filterDomain.FilterGeometry
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/filters/geometry [post]
func (h *FilterHandler) CreateRawGeometry(c *fiber.Ctx) error {
	var geometry filterDomain.FilterGeometry

	if err := c.BodyParser(&geometry); err != nil {
		return errors.NewBadRequestError(err, "Invalid request body")
	}
	h.logger.Debug("CreateRawGeometry", zap.Any("geometry", geometry))

	createdGeometry, err := h.filterGeomService.CreateRawGeometry(c.Context(), &geometry)
	if err != nil {

		return err
	}

	return c.Status(fiber.StatusCreated).JSON(createdGeometry)
}

// @Summary Get raw geometries
// @Description Get raw geometry by id
// @Tags raw-geometry
// @Produce json
// @Param geometry_id path int true "Geometry id"
// @Success 200 {array} filterDomain.FilterGeometry
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/filters/{geometry_id}/geometry [get]
func (h *FilterHandler) GetRawGeometries(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return errors.NewBadRequestError(err, "Invalid filterID")
	}

	geometries, err := h.filterGeomService.GetRawGeometryByID(c.Context(), int64(id))
	if err != nil {
		return err
	}

	return c.JSON(geometries)
}

// @Summary Get filter geometries
// @Description Get all geometries for a specific filter
// @Tags filter-geometry
// @Produce json
// @Param filter_id path int true "Filter ID"
// @Success 200 {array} filterDomain.FilterGeometry
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/filters/{filter_id}/geometry [get]
func (h *FilterHandler) GetFilterGeometries(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid ID",
		})
	}

	geometries, err := h.filterGeomService.GetGeometryByID(c.Context(), int64(id))
	if err != nil {
		h.logger.Error("Failed to get filter geometries", zap.Error(err))
		return err
	}

	return c.JSON(geometries)
}

// @Summary Delete filter geometry
// @Description Delete geometry by ID
// @Tags filter-geometry
// @Param id path int true "Geometry ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/filters/geometry/{id} [delete]
func (h *FilterHandler) DeleteFilterGeometry(c *fiber.Ctx) error {
	geometryID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid geometry ID",
		})
	}

	err = h.filterGeomService.DeleteFilterGeometry(c.Context(), uint64(geometryID))
	if err != nil {
		h.logger.Error("Failed to delete filter geometry", zap.Error(err))
		if err.Error() == "geometry not found" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
