package residentEstateRepoDB

import (
	"github.com/SoySergo/backend/internal/database"
	residentEstateDomainRepository "github.com/SoySergo/backend/internal/modules/resident_estate/domain/repository"
	"go.uber.org/zap"
)

type ResidentEstateRepo struct {
	db        *database.PostgresDB
	cacheRepo residentEstateDomainRepository.CacheRepository
	logger    *zap.Logger
}

func NewResidentEstateRepository(
	db *database.PostgresDB,
	logger *zap.Logger,
	cacheRepo residentEstateDomainRepository.CacheRepository) residentEstateDomainRepository.ResidentEstateRepository {
	return &ResidentEstateRepo{db: db, logger: logger, cacheRepo: cacheRepo}
}
