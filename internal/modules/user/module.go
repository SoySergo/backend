package user

import (
	"github.com/SoySergo/backend/internal/database"
	repository "github.com/SoySergo/backend/internal/modules/user/repository"
	service "github.com/SoySergo/backend/internal/modules/user/service"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"go.uber.org/zap"
)

func RegisterUserModule(app *fiber.App,
	db *database.PostgresDB,
	redis *redis.Client,
	logger *zap.Logger,

) service.OwnerService {
	ownerRepo := repository.NewOwnerRepository(db, logger)
	ownerService := service.NewOwnerService(ownerRepo, logger)

	return ownerService

}
