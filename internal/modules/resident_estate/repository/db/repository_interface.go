package residentEstateRepoDB

import (
	"context"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/modules/resident_estate/domain"
	"go.uber.org/zap"
)

type ResidentEstateRepository interface {
	SaveBatch(ctx context.Context, objects []domain.ResidentEstatePrepare) error
}

type ResidentEstateRepo struct {
	db     *database.PostgresDB
	logger *zap.Logger
}

func NewResidentEstateRepository(db *database.PostgresDB, logger *zap.Logger) ResidentEstateRepository {
	return &ResidentEstateRepo{db: db, logger: logger}
}

type CacheRepository interface {
}
