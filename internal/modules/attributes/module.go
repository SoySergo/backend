package attributes

import (
	"github.com/SoySergo/backend/internal/database"
	attributes "github.com/SoySergo/backend/internal/modules/attributes/repository"

	"github.com/SoySergo/backend/internal/translator"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"go.uber.org/zap"
)

func RegisterAttributesModule(
	app *fiber.App,
	db *database.PostgresDB,
	redis *redis.Client,
	logger *zap.Logger,
	translator *translator.Translator,
) AttributesService {
	repo := attributes.NewAttributesRepository(db, redis, logger, translator)
	service := NewAttributesService(repo, logger)

	return service
}
