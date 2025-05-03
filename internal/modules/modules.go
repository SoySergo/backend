package modules

import (
	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/modules/attributes"
	"github.com/SoySergo/backend/internal/modules/attributes/repository"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/redis/go-redis/v9"

	"go.uber.org/zap"
)

func RegisterModules(
	db *database.PostgresDB,
	redis *redis.Client,
	logger *zap.Logger,
	translator *translator.Translator,
) {
	// Модуль атрибутов
	attributeRepo := repository.NewAttributesRepository(db, redis, logger, translator)
	attributeService := attributes.NewService(attributeRepo, logger)

	logger.Debug("use attribute service", zap.Any("module", attributeService))
}
