package location

import (
	"context"

	domain "github.com/SoySergo/backend/internal/modules/location/domain"
	locationModels "github.com/SoySergo/backend/internal/modules/location/domain/models"
	location "github.com/SoySergo/backend/internal/modules/location/repository"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/SoySergo/backend/internal/utils"
	"github.com/paulmach/orb/geojson"
	"go.uber.org/zap"
)

type LocationService interface {
	AdministrativeAllTranslations(ctx context.Context, adminID int) ([]translator.TranslationField, error)
	AdministrativeBatchTranslations(ctx context.Context, adminIDs map[int]string) (map[utils.TranslateMapKey]string, error)
	BatchReverseWithIDs(
		ctx context.Context,
		objectPoints map[uint64]geojson.Point) (
		map[uint64]domain.ReversLocationRaw, error)
	ReverseWithIDs(ctx context.Context, objectPoints map[uint64]geojson.Point) (
		map[uint64]domain.ReversLocationIDsRaw, error)
	GetShortLocationAllTranslations(ctx context.Context, input locationModels.InputShortAdmins) (*locationModels.OutputShortAdmins, error)
}

type LocationServ struct {
	Repository location.Repository
	logger     *zap.Logger
}

func NewLocationService(Repository location.Repository, logger *zap.Logger) LocationService {
	return &LocationServ{Repository: Repository, logger: logger}
}
