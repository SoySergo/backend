package modules

import (
	"time"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/modules/attributes"
	authModule "github.com/SoySergo/backend/internal/modules/auth"
	"github.com/SoySergo/backend/internal/modules/category"
	"github.com/SoySergo/backend/internal/modules/location"
	residentestate "github.com/SoySergo/backend/internal/modules/resident_estate"
	userModule "github.com/SoySergo/backend/internal/modules/user"
	"github.com/SoySergo/backend/internal/queue"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"go.uber.org/zap"
)

func RegisterModules(
	app *fiber.App,
	db *database.PostgresDB,
	redis *redis.Client,
	logger *zap.Logger,
	translator *translator.Translator,
	queues *queue.Queues,
	accessTokenTTL time.Duration,
	refreshTokenTTL time.Duration,
	jwtSecret string,
	googleClientID string,
	facebookAppID string,
) {
	validate := validator.New()

	// user
	ownerServ, userServ, userHandl := userModule.RegisterUserModule(app, db, redis, logger)

	authModule := authModule.NewAuthModule(
		app,
		db,
		*userServ,
		logger,
		accessTokenTTL,
		refreshTokenTTL,
		jwtSecret,
		googleClientID,
		facebookAppID)

	userHandl.RegisterRoutes(authModule.Middleware)
	// Модуль атрибутов
	attrService := attributes.RegisterAttributesModule(app, db, redis, logger, translator)

	//Location
	locationService := location.RegisterLocationModule(app, db, redis, logger)

	categoryService := category.RegisterCategoryModule(db, redis, logger)

	// Модуль resident_estate
	residentestate.RegisterResidentEstateModule(
		app,
		db,
		logger,
		validate,
		queues,
		locationService,
		ownerServ,
		attrService,
		categoryService,
	)

}
