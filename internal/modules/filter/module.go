package filterModule

import (
	"context"
	"time"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/middlewares"

	filterDomainService "github.com/SoySergo/backend/internal/modules/filter/domain/service"
	filterHttpHandler "github.com/SoySergo/backend/internal/modules/filter/handler/http"
	filterRepository "github.com/SoySergo/backend/internal/modules/filter/repository"
	filterService "github.com/SoySergo/backend/internal/modules/filter/service"
	filterWorker "github.com/SoySergo/backend/internal/modules/filter/worker"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type FilterModule struct {
	filterGeomService           filterDomainService.FilterGeometryService
	filterResidentEstateService filterDomainService.FiltersResidentEstateService
	handler                     *filterHttpHandler.FilterHandler
	worker                      *filterWorker.FilterCleaner
	logger                      *zap.Logger
}

func RegisterFilterModule(
	db *database.PostgresDB,
	logger *zap.Logger,
	app *fiber.App,
	authMiddleware *middlewares.AuthMiddleware,
	api fiber.Router,
) *FilterModule {
	// Initialize repositories
	filterRepo := filterRepository.NewFiltersResidentEstateRepository(db, logger)
	geometryRepo := filterRepository.NewFilterGeometryRepository(db, logger)

	// Initialize service
	filterSvc := filterService.NewFilterService(filterRepo, geometryRepo, logger)
	filterGeomSvc := filterService.NewFilterGeometry(geometryRepo, logger)

	// Initialize handler
	filterHandler := filterHttpHandler.NewFilterHandler(filterSvc, filterGeomSvc, logger)

	filterWorker := filterWorker.NewCleaner(logger, filterGeomSvc, 24*time.Hour)

	return &FilterModule{
		filterGeomService:           filterGeomSvc,
		filterResidentEstateService: filterSvc,
		handler:                     filterHandler,
		worker:                      filterWorker,
		logger:                      logger,
	}
}

func (m *FilterModule) RegisterRoutes(api fiber.Router, authMiddleware *middlewares.AuthMiddleware) {
	authRoutes := api.Group("/filters", authMiddleware.AuthRequired())
	dAuthRoutes := api.Group("/filter-geometry")

	// Filter CRUD routes
	authRoutes.Post("/", m.handler.CreateFilter)
	authRoutes.Get("/", m.handler.GetUserFilters)
	authRoutes.Get("/last-used", m.handler.GetLastUsedFilter)
	authRoutes.Get("/:id", m.handler.GetFilterByID)
	authRoutes.Put("/:id", m.handler.UpdateFilter)
	authRoutes.Delete("/:id", m.handler.DeleteFilter)
	authRoutes.Patch("/:id/use", m.handler.MarkFilterAsUsed)

	// Geometry routes
	dAuthRoutes.Post("/raw", m.handler.CreateRawGeometry)
	dAuthRoutes.Get("/raw/:id", m.handler.GetRawGeometries)
	dAuthRoutes.Get("/:id", m.handler.GetFilterGeometries)
	authRoutes.Delete("/geometry/:id", m.handler.DeleteFilterGeometry)
}

// Start запускает воркер модуля
func (m *FilterModule) Start(ctx context.Context) {
	m.worker.Start(ctx)
	m.logger.Info("FilterModule: started")
}

// Stop завершает работу воркера
func (m *FilterModule) Stop() {
	m.logger.Info("FilterModule: stopped")
	m.worker.Stop()
}

func (m *FilterModule) GetFilterServices() (filterDomainService.FilterGeometryService, filterDomainService.FiltersResidentEstateService) {
	return m.filterGeomService, m.filterResidentEstateService
}
