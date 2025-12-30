package autoSearchModule

import (
	"context"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/middlewares"
	autoSearchDomainRepository "github.com/SoySergo/backend/internal/modules/autosearch/domain/repository"
	autoSearchDomainService "github.com/SoySergo/backend/internal/modules/autosearch/domain/service"
	autoSearchSettingsHttpHandler "github.com/SoySergo/backend/internal/modules/autosearch/handler/http"
	autoSearchRepository "github.com/SoySergo/backend/internal/modules/autosearch/repository"
	autoSearchSettingsRepository "github.com/SoySergo/backend/internal/modules/autosearch/repository"
	autoSearchService "github.com/SoySergo/backend/internal/modules/autosearch/service"
	autoSearchWorker "github.com/SoySergo/backend/internal/modules/autosearch/worker"
	markerService "github.com/SoySergo/backend/internal/modules/markers/service"
	notificationService "github.com/SoySergo/backend/internal/modules/notification/service"
	residentEstateDomainService "github.com/SoySergo/backend/internal/modules/resident_estate/domain/service"
	residentEstateQueue "github.com/SoySergo/backend/internal/modules/resident_estate/queue"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// Получить пользователей у кого активирован подбор и активен выбранный канал
// Вернуть id фильтра

type AutoSearchModule struct {
	logger            *zap.Logger
	residentEstateSvc residentEstateDomainService.ResidentEstateService
	settingsRepo      autoSearchDomainRepository.SettingsRepository
	settingsSvc       autoSearchDomainService.SettingsService
	settingsHandler   *autoSearchSettingsHttpHandler.AutoSearchSettingsHandler
	autoSearchHandler *autoSearchSettingsHttpHandler.AutoSearchEstateHandler
	worker            *autoSearchWorker.PropertyMatchWorker
}

func NewAutoSearchModule(
	db *database.PostgresDB,
	residentEstateSvc residentEstateDomainService.ResidentEstateService,
	residentEstateQueueMQ *residentEstateQueue.PropertyMatchQueue,
	markersSvc *markerService.MarkerService,
	notification notificationService.NotificationService,
	logger *zap.Logger,
) *AutoSearchModule {

	settingsRepo := autoSearchSettingsRepository.NewAutoSearchSettingsRepository(db, logger)
	settingsSvc := autoSearchService.NewAutoSearchSettingsService(logger, settingsRepo)
	settingsHandler := autoSearchSettingsHttpHandler.NewAutoSearchSettingsHandler(logger, settingsSvc)

	autoSearchRepo := autoSearchRepository.NewAutoSearchRepository(db, logger)
	autoSeratchSvc := autoSearchService.NewAutoSearchService(logger, autoSearchRepo, residentEstateSvc)
	autoSeratchHandler := autoSearchSettingsHttpHandler.NewAutoSearchEstateHandler(logger, autoSeratchSvc)

	worker := autoSearchWorker.NewPropertyMatchWorker(residentEstateSvc, residentEstateQueueMQ, autoSearchRepo, settingsRepo, markersSvc, notification, logger)
	return &AutoSearchModule{
		logger:            logger,
		residentEstateSvc: residentEstateSvc,
		settingsRepo:      settingsRepo,
		settingsSvc:       settingsSvc,
		settingsHandler:   settingsHandler,
		autoSearchHandler: autoSeratchHandler,
		worker:            worker,
	}

	// Список объектов:
	// Добавить объект в подбор пользователю
	// Получить список объектов пользователя вернуть ids объектов (через estate сделать, прокинуть в сервисах
	// получение списка id объектов)

	// worker:
	// Создать канал для сбора объектов + переодическое сохранение в бд пакетная вставка
}

func (m *AutoSearchModule) RegisterRoutes(api fiber.Router, authMiddleware *middlewares.AuthMiddleware) {

	group := api.Group("/auto_search", authMiddleware.AuthRequired())
	group.Get("/resident_estate", m.autoSearchHandler.GetAutoSearchList)

	group.Get("/:id", m.settingsHandler.GetUserSettings)
	group.Get("/", m.settingsHandler.GetUserSettingsList)
	group.Post("/", m.settingsHandler.CreateSettings)
	group.Patch("/:id", m.settingsHandler.UpdateSettings)
	group.Delete("/:id", m.settingsHandler.DeleteSettings)

	// Список подобранных
	// Получить список подобранных по id подборки + userID

}

// Start запускает воркер модуля
func (m *AutoSearchModule) Start(ctx context.Context) {
	m.worker.Start(ctx)
	m.logger.Info("AutoSearchModule: started")
}

// Stop завершает работу воркера
func (m *AutoSearchModule) Stop() {
	m.logger.Info("AutoSearchModule: stopped")
	m.worker.Stop()
}

func (m *AutoSearchModule) GetAutoSearchServices() autoSearchDomainService.SettingsService {
	return m.settingsSvc
}
