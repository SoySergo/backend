package modules

import (
	"context"

	"github.com/SoySergo/backend/config"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/middlewares"
	"github.com/SoySergo/backend/internal/modules/attributes"
	authModule "github.com/SoySergo/backend/internal/modules/auth"
	autoSearchModule "github.com/SoySergo/backend/internal/modules/autosearch"
	"github.com/SoySergo/backend/internal/modules/category"
	filterModule "github.com/SoySergo/backend/internal/modules/filter"
	"github.com/SoySergo/backend/internal/modules/location"
	markersModule "github.com/SoySergo/backend/internal/modules/markers"
	mediaModule "github.com/SoySergo/backend/internal/modules/media"
	notificationModule "github.com/SoySergo/backend/internal/modules/notification"
	residentEstateModule "github.com/SoySergo/backend/internal/modules/resident_estate"
	userModule "github.com/SoySergo/backend/internal/modules/user"
	"github.com/SoySergo/backend/internal/translator"
	jwtUtils "github.com/SoySergo/backend/internal/utils/jwt_utils"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"go.uber.org/zap"
)

// Module описывает интерфейс жизненного цикла для модулей
type Module interface {
	Start(ctx context.Context) error
	Stop() error
}

// WorkerModule описывает интерфейс модуля, который содержит запускаемый и останавливаемый воркер
type WorkerModule interface {
	Start(ctx context.Context)
	Stop()
}

func RegisterModules(
	ctx context.Context,
	fiber *fiber.App,
	cfg *config.Config,
	db *database.PostgresDB,
	redis *redis.Client,
	logger *zap.Logger,
	translator *translator.Translator,
	authMiddleware *middlewares.AuthMiddleware,
	jwtService jwtUtils.JWTService,
	googleClientID string,
	facebookAppID string,
) []WorkerModule {
	validate := validator.New()
	modules := make([]WorkerModule, 0)

	api := fiber.Group("/api/v1")

	// Notification
	notification := notificationModule.RegisterNotificationModule(logger, &cfg.WSApi)
	notificationSvc := notification.GetService()
	notification.Start(ctx)
	modules = append(modules, notification)

	// User module
	ownerServ, userServ, userHandl := userModule.RegisterUserModule(fiber, api, db, redis, logger, authMiddleware)
	authModule.NewAuthModule(fiber, db, *userServ, logger, googleClientID, facebookAppID, authMiddleware, jwtService, api)
	userHandl.RegisterRoutes(authMiddleware, api)

	attrService := attributes.RegisterAttributesModule(fiber, db, redis, logger, translator)
	locationService := location.RegisterLocationModule(fiber, db, redis, logger)
	categoryService := category.RegisterCategoryModule(db, redis, logger)

	// Media
	media := mediaModule.NewModule(db, redis, logger)
	media.RegisterRoutes(api, authMiddleware)
	media.Start(ctx)
	mediaSvc := media.GetMediaService()

	// Фильтры
	filter := filterModule.RegisterFilterModule(db, logger, fiber, authMiddleware, api)
	filter.RegisterRoutes(api, authMiddleware)
	filter.Start(ctx)
	modules = append(modules, filter)
	filterGeomsvc, filterSvc := filter.GetFilterServices()

	// Маркеры
	markers := markersModule.NewModule(db, logger)
	markers.RegisterRoutes(api, authMiddleware)
	markers.Start(ctx)
	modules = append(modules, markers)
	markerSvc := markers.GetService()

	// Resident estate
	residentEstate := residentEstateModule.NewModule(
		db, redis, logger, validate, locationService,
		ownerServ, attrService, categoryService,
		mediaSvc, filterGeomsvc, filterSvc,
		*markerSvc,
	)
	residentEstate.RegisterRoutes(api, authMiddleware)
	residentEstate.Start(ctx)
	residentEstateSvc := residentEstate.GetResidentEstateService()
	residentEstateQueueMQ := residentEstate.GetQueueMatchQuery()
	modules = append(modules, residentEstate)

	// AutoSearch
	autoSearch := autoSearchModule.NewAutoSearchModule(db, residentEstateSvc, residentEstateQueueMQ, markerSvc, notificationSvc, logger)
	autoSearch.RegisterRoutes(api, authMiddleware)
	autoSearch.Start(ctx)
	modules = append(modules, autoSearch)

	return modules
}
