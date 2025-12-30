package attributes

import (
	"context"

	"github.com/SoySergo/backend/internal/database"
	attributesModels "github.com/SoySergo/backend/internal/modules/attributes/domain/models"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/SoySergo/backend/internal/utils"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Repository interface {
	GetIdByName(ctx context.Context, name string) (int, error)
	GetIdsByNames(ctx context.Context, names []string) (*IdsResp, error)
	GetIdsTypeName(ctx context.Context, attrs []attributesModels.AttributeTypeName) (*IdsResp, error)
	InsertAttribute(ctx context.Context, name string) (*attributesModels.Attribute, error)
	InsertAttributes(ctx context.Context, names []attributesModels.AttributeTypeName) ([]attributesModels.Attribute, error)
	InsertAttributeTranslationsBatch(ctx context.Context, items []attributesModels.AttributeCreateTranslations) error
	GetById(ctx context.Context, id int, lang string) (*attributesModels.AttributeTranslated, error)
	TranslateBatchAttributes(ctx context.Context, attributes *[]attributesModels.Attribute) (
		[]attributesModels.AttributeCreateTranslations,
		error,
	)
	InsertConnectionWithEstate(ctx context.Context, attributes []attributesModels.AttributesConnectionWithEstate) error
	GetTranslationsWithIDs(ctx context.Context, ids map[int]struct{}, lang *string) (map[utils.TranslateMapKey]string, error)
	GetAttributeTranslationsByIDs(ctx context.Context, ids map[int]struct{}, lang string) (map[string]attributesModels.AttributeTranslation, error)
	GetAttributesForEstate(ctx context.Context, estateID uint64, lang string) ([]attributesModels.AttributeTranslationWithType, error)
	GetAttributesForMultipleEstates(ctx context.Context, estateIDs map[uint64]struct{}, lang string) (map[uint64][]attributesModels.AttributeTranslationWithType, error)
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
