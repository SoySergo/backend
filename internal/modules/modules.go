package modules

import (
	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/modules/attributes"
	"github.com/SoySergo/backend/internal/modules/category"
	"github.com/SoySergo/backend/internal/modules/location"
	residentestate "github.com/SoySergo/backend/internal/modules/resident_estate"
	"github.com/SoySergo/backend/internal/modules/user"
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
) {
	validate := validator.New()
	// Модуль атрибутов
	attrService := attributes.RegisterAttributesModule(app, db, redis, logger, translator)
	// user
	ownerService := user.RegisterUserModule(app, db, redis, logger)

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
		ownerService,
		attrService,
		categoryService,
	)

}
