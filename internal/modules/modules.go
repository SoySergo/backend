package modules

import (
	"context"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/middlewares"
	"github.com/SoySergo/backend/internal/modules/attributes"
	authModule "github.com/SoySergo/backend/internal/modules/auth"
	"github.com/SoySergo/backend/internal/modules/category"
	filterModule "github.com/SoySergo/backend/internal/modules/filter"
	"github.com/SoySergo/backend/internal/modules/location"
	residentestate "github.com/SoySergo/backend/internal/modules/resident_estate"
	userModule "github.com/SoySergo/backend/internal/modules/user"
	"github.com/SoySergo/backend/internal/queue"
	"github.com/SoySergo/backend/internal/translator"
	jwtUtils "github.com/SoySergo/backend/internal/utils/jwt_utils"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"go.uber.org/zap"
)

func RegisterModules(
	ctx context.Context,
	app *fiber.App,
	db *database.PostgresDB,
	redis *redis.Client,
	logger *zap.Logger,
	translator *translator.Translator,
	queues *queue.Queues,
	authMiddleware *middlewares.AuthMiddleware,
	jwtService jwtUtils.JWTService,
	googleClientID string,
	facebookAppID string,
) {
	validate := validator.New()

	// user
	ownerServ, userServ, userHandl := userModule.RegisterUserModule(app, db, redis, logger, authMiddleware)
	authModule.NewAuthModule(
		app,
		db,
		*userServ,
		logger,
		googleClientID,
		facebookAppID,
		authMiddleware,
		jwtService,
	)

	userHandl.RegisterRoutes(authMiddleware)
	// Модуль атрибутов
	attrService := attributes.RegisterAttributesModule(app, db, redis, logger, translator)

	//Location
	locationService := location.RegisterLocationModule(app, db, redis, logger)

	categoryService := category.RegisterCategoryModule(db, redis, logger)

	filterMod := filterModule.RegisterFilterModule(db, logger, app, authMiddleware)

	// Модуль resident_estate
	rEstateSvc := residentestate.RegisterResidentEstateModule(
		app,
		ctx,
		db,
		logger,
		validate,
		queues,
		locationService,
		ownerServ,
		attrService,
		categoryService,
	)

	RegisterWorkers(ctx, logger, queues, rEstateSvc, filterMod.FilterGeomService)

}
