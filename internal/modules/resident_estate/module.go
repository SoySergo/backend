package residentestate

import (
	"context"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/modules/attributes"
	category "github.com/SoySergo/backend/internal/modules/category/service"
	locationService "github.com/SoySergo/backend/internal/modules/location/service"
	userService "github.com/SoySergo/backend/internal/modules/user/service"
	"github.com/SoySergo/backend/internal/queue"

	handler "github.com/SoySergo/backend/internal/modules/resident_estate/api"
	residentEstateRepoDB "github.com/SoySergo/backend/internal/modules/resident_estate/repository/db"
	"github.com/SoySergo/backend/internal/modules/resident_estate/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func RegisterResidentEstateModule(
	app *fiber.App,
	ctx context.Context,
	db *database.PostgresDB,
	logger *zap.Logger,
	validator *validator.Validate,
	queues *queue.Queues,
	locationService locationService.LocationService,
	ownerService userService.OwnerService,
	attrService attributes.AttributesService,
	categoryService category.CategoryService,
) service.ParseResidentEstateService {
	residentEsRepo := residentEstateRepoDB.NewResidentEstateRepository(db, logger)
	// Service
	residentEstateService := service.NewParseResidentEstateService(
		logger,
		*queues,
		residentEsRepo,
		ownerService,
		attrService,
		locationService,
		categoryService,
	)

	// Handler
	RegisterResidentEstateRoutes(app, logger, validator, residentEstateService)

	return residentEstateService
}

func RegisterResidentEstateRoutes(
	app *fiber.App,
	logger *zap.Logger,
	validator *validator.Validate,
	service service.ParseResidentEstateService) {
	h := handler.NewParseHandler(logger, validator, service)

	resident := app.Group("/resident_estate")
	resident.Post("/parse", h.HandleParse)

	logger.Debug("RegisterResidentEstateRoutes")
}
