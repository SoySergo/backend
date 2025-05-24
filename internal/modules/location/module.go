package location

import (
	"github.com/SoySergo/backend/internal/database"
	repository "github.com/SoySergo/backend/internal/modules/location/repository"
	service "github.com/SoySergo/backend/internal/modules/location/service"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func RegisterLocationModule(app *fiber.App, db *database.PostgresDB, redis *redis.Client, logger *zap.Logger) service.LocationService {
	repo := repository.NewRepository(db, redis, logger)
	service := service.NewLocationService(repo, logger)

	return service
}
