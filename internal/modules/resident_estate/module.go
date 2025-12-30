package residentEstateModule

import (
	"context"
	"time"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/middlewares"
	"github.com/SoySergo/backend/internal/modules/attributes"
	category "github.com/SoySergo/backend/internal/modules/category/service"
	filterDomainService "github.com/SoySergo/backend/internal/modules/filter/domain/service"
	locationService "github.com/SoySergo/backend/internal/modules/location/service"
	markerService "github.com/SoySergo/backend/internal/modules/markers/service"
	mediaDomainService "github.com/SoySergo/backend/internal/modules/media/domain/service"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	"github.com/redis/go-redis/v9"

	residentEstateDomainService "github.com/SoySergo/backend/internal/modules/resident_estate/domain/service"
	residentEstateHttpHandler "github.com/SoySergo/backend/internal/modules/resident_estate/handler/http"
	residentEstateQueue "github.com/SoySergo/backend/internal/modules/resident_estate/queue"
	residentEstateRepositoryCache "github.com/SoySergo/backend/internal/modules/resident_estate/repository/cache"
	residentEstateRepoDB "github.com/SoySergo/backend/internal/modules/resident_estate/repository/db"
	residentEstateService "github.com/SoySergo/backend/internal/modules/resident_estate/service"
	residentEstateWorker "github.com/SoySergo/backend/internal/modules/resident_estate/worker"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type ResidentEstateModule struct {
	handler         *residentEstateHttpHandler.ResidentEstateHandler
	service         residentEstateDomainService.ResidentEstateService
	worker          *residentEstateWorker.ResidentEstateWorker
	queueMatchQuery *residentEstateQueue.PropertyMatchQueue
	logger          *zap.Logger
}

// NewModule создаёт модуль жилой недвижимости
func NewModule(
	db *database.PostgresDB,
	redis *redis.Client,
	logger *zap.Logger,
	validator *validator.Validate,
	locationSvc locationService.LocationService,
	ownerSvc userDomain.OwnerService,
	attrSvc attributes.AttributesService,
	categorySvc category.CategoryService,
	mediaSvc mediaDomainService.MediaService,
	filterGeomSvc filterDomainService.FilterGeometryService,
	filterSvc filterDomainService.FiltersResidentEstateService,
	markerSvc markerService.MarkerService,
) *ResidentEstateModule {

	cacheRepo := residentEstateRepositoryCache.NewCacheRepository(redis, logger)
	// Репозиторий
	repo := residentEstateRepoDB.NewResidentEstateRepository(db, logger, cacheRepo)

	// Воркер
	worker := residentEstateWorker.NewResidentEstateWorker(
		repo,
		logger,
		100,           // batch size
		2*time.Minute, // flush interval
	)

	//
	queueMatchQuery := residentEstateQueue.NewPropertyMatchQueue()

	// Сервис
	svc := residentEstateService.NewResidentEstateService(
		logger,
		worker,
		queueMatchQuery,
		repo,
		ownerSvc,
		attrSvc,
		locationSvc,
		categorySvc,
		mediaSvc,
		filterGeomSvc,
		filterSvc,
		markerSvc,
	)

	// Хендлер
	handler := residentEstateHttpHandler.NewResidentEstateHandler(logger, validator, svc)

	module := &ResidentEstateModule{
		handler:         handler,
		service:         svc,
		worker:          worker,
		logger:          logger,
		queueMatchQuery: queueMatchQuery,
	}

	return module
}

// GetService
func (m *ResidentEstateModule) GetResidentEstateService() residentEstateDomainService.ResidentEstateService {
	return m.service
}

// Start запускает воркер модуля
func (m *ResidentEstateModule) Start(ctx context.Context) {
	m.worker.Start(ctx)
	m.logger.Info("resident estate module started")
}

// Stop завершает работу воркера
func (m *ResidentEstateModule) Stop() {
	m.logger.Info("resident estate module stopped")
	m.worker.Stop()
}

// RegisterRoutes регистрирует HTTP-маршруты
func (m *ResidentEstateModule) RegisterRoutes(api fiber.Router, authMiddleware *middlewares.AuthMiddleware) {
	res := api.Group("/resident_estate", authMiddleware.OptionalAuth())
	res.Post("/parse", m.handler.HandleParse)
	res.Get("/listing", m.handler.Listing)
	res.Get("/tiles/:z/:x/:y", m.handler.ListingForTile)
	res.Get("/count", m.handler.GetCount)
	res.Get("/:id", m.handler.GetResidentEstateDetails)

	onlyAdmin := api.Group("/admin", authMiddleware.AdminOnly())
	onlyAdmin.Post("/resident_estate/create_description/:id/:lang", m.handler.SaveDescription)
	onlyAdmin.Put("/resident_estate/change_price", m.handler.ChangePrice)
	m.logger.Debug("resident estate module: routes registered")

}

// GetHandler для тестирования
func (m *ResidentEstateModule) GetHandler() *residentEstateHttpHandler.ResidentEstateHandler {
	return m.handler
}

// GetWorker для мониторинга
func (m *ResidentEstateModule) GetWorker() *residentEstateWorker.ResidentEstateWorker {
	return m.worker
}

// GetQueueMatchQuery
func (m *ResidentEstateModule) GetQueueMatchQuery() *residentEstateQueue.PropertyMatchQueue {
	return m.queueMatchQuery
}
