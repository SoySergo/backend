package filterModule

import (
	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/middlewares"

	filterDomainService "github.com/SoySergo/backend/internal/modules/filter/domain/service"
	filterHttpHandler "github.com/SoySergo/backend/internal/modules/filter/handler/http"
	filterRepository "github.com/SoySergo/backend/internal/modules/filter/repository"
	filterService "github.com/SoySergo/backend/internal/modules/filter/service"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type FilterModule struct {
	FilterGeomService           filterDomainService.FilterGeometryService
	FilterResidentEstateService filterDomainService.FiltersResidentEstateService
}

func RegisterFilterModule(
	db *database.PostgresDB,
	logger *zap.Logger,
	app *fiber.App,
	authMiddleware *middlewares.AuthMiddleware) *FilterModule {
	// Initialize repositories
	filterRepo := filterRepository.NewFiltersResidentEstateRepository(db, logger)
	geometryRepo := filterRepository.NewFilterGeometryRepository(db, logger)

	// Initialize service
	filterSvc := filterService.NewFilterService(filterRepo, geometryRepo, logger)
	filterGeomSvc := filterService.NewFilterGeometry(geometryRepo, logger)

	// Initialize handler
	filterHandler := filterHttpHandler.NewFilterHandler(app, filterSvc, filterGeomSvc, logger)

	filterHandler.SetupFilterRoutes(app, authMiddleware)

	return &FilterModule{FilterGeomService: filterGeomSvc, FilterResidentEstateService: filterSvc}
}
