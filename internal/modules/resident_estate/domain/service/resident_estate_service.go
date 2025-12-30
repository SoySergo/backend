package residentEstateDomainService

import (
	"context"

	filterDTO "github.com/SoySergo/backend/internal/modules/filter/domain/dto"
	residentEstateDomain "github.com/SoySergo/backend/internal/modules/resident_estate/domain"
	residentEstateDto "github.com/SoySergo/backend/internal/modules/resident_estate/domain/dto"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
)

type ResidentEstateService interface {
	ProcessData(ctx context.Context, data []residentEstateDto.ResidentEstateInputFromParse)
	SaveBatch(ctx context.Context, objects []residentEstateDomain.ResidentEstatePrepare) error
	Listing(ctx context.Context, filters filterDTO.ResidentEstateFilterQuery, userID int) (residentEstateModels.ListingResponse, error)
	ListingForTile(ctx context.Context, filters filterDTO.ResidentEstateFilterQuery, z, x, y int, userID int) ([]byte, error)
	GetCount(ctx context.Context, filters filterDTO.ResidentEstateFilterQuery, userID int) (int64, error)
	GetResidentEstateDetails(ctx context.Context, id uint64, lang string) (*residentEstateModels.ResidentEstateDetailsResponse, error)
	CreateDescription(ctx context.Context, estateID uint64, lang string, description *string) error
	GetListByIds(ctx context.Context, page int, lang string, ids []uint64) (residentEstateModels.ListingResponse, error)
	SaveRawEstate(ctx context.Context, estate *residentEstateModels.ResidentEstateBase) error
	GetShortEstateDetails(ctx context.Context, estateID uint64) (
		*residentEstateModels.ResidentEstateShortFullTranslate, error,
	)
	ChangePrice(ctx context.Context, estateID uint64, newPrice int) error
}
