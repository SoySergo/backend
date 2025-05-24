package location

import (
	"context"

	"github.com/SoySergo/backend/internal/database"
	domain "github.com/SoySergo/backend/internal/modules/location/domain"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/SoySergo/backend/internal/utils"
	"github.com/paulmach/orb/geojson"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type LocationRepo struct {
	db     *database.PostgresDB
	redis  *redis.Client
	logger *zap.Logger
}

type Repository interface {
	Reverse(ctx context.Context, objectPoint geojson.Point, objectID uint64) (uint64, domain.ReversLocationIDsRaw, error)
	BatchReverseWithIDs(ctx context.Context, objectPoints map[uint64]geojson.Point) (map[uint64]domain.ReversLocationRaw, error)
	AdministrativeAllTranslations(ctx context.Context, adminID int) (*[]translator.TranslationField, error)
	AdministrativeBatchTranslations(ctx context.Context, adminIDs map[int]string) (map[utils.TranslateMapKey]string, error)
}

func NewRepository(
	db *database.PostgresDB,
	redis *redis.Client,
	logger *zap.Logger,
) Repository {
	return &LocationRepo{db: db, redis: redis, logger: logger}
}
