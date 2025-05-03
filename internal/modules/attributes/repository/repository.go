package repository

import (
	"context"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/modules/attributes/domain"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Repository interface {
	GetIdByName(ctx context.Context, name string) (int, error)
	GetIdsByNames(ctx context.Context, names []string) (*IdsResp, error)
	InsertAttribute(ctx context.Context, name string) (*domain.Attribute, error)
	InsertAttributes(ctx context.Context, names []string) ([]domain.Attribute, error)
	InsertAttributeTranslationsBatch(ctx context.Context, items []domain.AttributeCreateTranslations) error
	GetById(ctx context.Context, id int, lang string) (*domain.AttributeTranslated, error)
	TranslateBatchAttributes(ctx context.Context, attributes *[]domain.Attribute) (
		[]domain.AttributeCreateTranslations,
		error,
	)
}

type pgRepo struct {
	db         *database.PostgresDB
	redis      *redis.Client
	logger     *zap.Logger
	translator *translator.Translator
}

func NewAttributesRepository(
	db *database.PostgresDB,
	redis *redis.Client,
	logger *zap.Logger,
	translator *translator.Translator,
) Repository {
	return &pgRepo{
		db:         db,
		redis:      redis,
		logger:     logger,
		translator: translator,
	}
}
