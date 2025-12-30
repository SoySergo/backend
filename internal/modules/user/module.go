package userModule

import (
	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/middlewares"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	userHttpHandler "github.com/SoySergo/backend/internal/modules/user/handler/http"
	userRepository "github.com/SoySergo/backend/internal/modules/user/repository"
	userService "github.com/SoySergo/backend/internal/modules/user/service"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"go.uber.org/zap"
)

func RegisterUserModule(app *fiber.App,
	api fiber.Router,
	db *database.PostgresDB,
	redis *redis.Client,
	logger *zap.Logger,
	authMiddleware *middlewares.AuthMiddleware,

) (userDomain.OwnerService, *userDomain.UserService, *userHttpHandler.UserHandler) {
	ownerRepo := userRepository.NewOwnerRepository(db, redis, logger)
	ownerService := userService.NewOwnerService(ownerRepo, logger)
	ownerHandler := userHttpHandler.NewOwnerHttpHandler(app, ownerService)
	ownerHandler.RegisterOwnerRoutes(authMiddleware, api)

	userRepo := userRepository.NewUserRepository(db, logger)
	userServ := userService.NewUserService(userRepo)
	userHandler := userHttpHandler.NewUserHttpHandler(app, userServ)

	return ownerService, &userServ, userHandler

}
