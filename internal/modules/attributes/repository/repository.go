package attributes

import (
	"context"

	"github.com/SoySergo/backend/internal/database"
	domain "github.com/SoySergo/backend/internal/modules/attributes/domain"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/SoySergo/backend/internal/utils"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Repository interface {
	GetIdByName(ctx context.Context, name string) (int, error)
	GetIdsByNames(ctx context.Context, names []string) (*IdsResp, error)
	GetIdsTypeName(ctx context.Context, attrs []domain.AttributeTypeName) (*IdsResp, error)
	InsertAttribute(ctx context.Context, name string) (*domain.Attribute, error)
	InsertAttributes(ctx context.Context, names []domain.AttributeTypeName) ([]domain.Attribute, error)
	InsertAttributeTranslationsBatch(ctx context.Context, items []domain.AttributeCreateTranslations) error
	GetById(ctx context.Context, id int, lang string) (*domain.AttributeTranslated, error)
	TranslateBatchAttributes(ctx context.Context, attributes *[]domain.Attribute) (
		[]domain.AttributeCreateTranslations,
		error,
	)
	InsertConnectionWithEstate(ctx context.Context, attributes []domain.AttributesConnectionWithEstate) error
	GetTranslationsWithIDs(ctx context.Context, ids map[int]struct{}, lang *string) (map[utils.TranslateMapKey]string, error)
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
