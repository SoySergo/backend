package residentestate

import (
	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/modules/attributes"
	category "github.com/SoySergo/backend/internal/modules/category/service"
	locationService "github.com/SoySergo/backend/internal/modules/location/service"
	userService "github.com/SoySergo/backend/internal/modules/user/service"
	"github.com/SoySergo/backend/internal/queue"
	"github.com/SoySergo/backend/internal/worker"

	handler "github.com/SoySergo/backend/internal/modules/resident_estate/api"
	residentEstateRepoDB "github.com/SoySergo/backend/internal/modules/resident_estate/repository/db"
	"github.com/SoySergo/backend/internal/modules/resident_estate/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func RegisterResidentEstateModule(
	app *fiber.App,
	db *database.PostgresDB,
	logger *zap.Logger,
	validator *validator.Validate,
	queues *queue.Queues,
	locationService locationService.LocationService,
	ownerService userService.OwnerService,
	attrService attributes.AttributesService,
	categoryService category.CategoryService,
) {
	residentEsRepo := residentEstateRepoDB.NewResidentEstateRepository(db, logger)
	// Service
	residentEstateService := service.NewParseResidentEstateService(
		logger,
		*queues,
		ownerService,
		attrService,
		locationService,
		categoryService,
	)

	go worker.StartSaveWorker(
		queues.SaveResidentQueue,
		residentEsRepo,
		logger,
	)

	// Handler
	RegisterResidentEstateRoutes(app, logger, validator, residentEstateService)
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
