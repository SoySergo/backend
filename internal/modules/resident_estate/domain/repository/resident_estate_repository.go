package residentEstateDomainRepository

import (
	"context"

	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
	locationDomainUtils "github.com/SoySergo/backend/internal/modules/location/domain/utils"
	markerDomain "github.com/SoySergo/backend/internal/modules/markers/domain"
	residentEstateDomain "github.com/SoySergo/backend/internal/modules/resident_estate/domain"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
)

type ResidentEstateRepository interface {
	SaveBatch(ctx context.Context, objects []residentEstateDomain.ResidentEstatePrepare) error
	ListingCount(
		ctx context.Context,
		filters filterDomain.ResidentEstateFiltersFool,
		page int,
		markers []*markerDomain.Marker,
	) (residentEstateModels.ListingDetails, error)
	Count(
		ctx context.Context,
		filters filterDomain.ResidentEstateFiltersFool,
		markers []*markerDomain.Marker,
	) (int64, error)
	Listing(ctx context.Context,
		filters filterDomain.ResidentEstateFiltersFool,
		page int,
		markers []*markerDomain.Marker,
	) ([]residentEstateModels.ResidentEstateListing, error)
	GetResidentEstatesPBF(
		ctx context.Context,
		tileBounds locationDomainUtils.TileBounds,
		filters filterDomain.ResidentEstateFiltersFool,
		markers []*markerDomain.Marker,
	) ([]byte, error)
	GetResidentEstatesClusteredPBF(
		ctx context.Context,
		tileBounds locationDomainUtils.TileBounds,
		filters filterDomain.ResidentEstateFiltersFool,
		markers []*markerDomain.Marker,
		zoomLevel int,
	) ([]byte, error)
	GetResidentEstateDetailByID(ctx context.Context, id uint64, lang string) (*residentEstateModels.ResidentEstateDetailsResponse, error)
	CreateDescription(ctx context.Context, estateID uint64, lang string, description *string) error
	GetListByIds(ctx context.Context, lang string, page int, ids []uint64) ([]residentEstateModels.ResidentEstateListing, error)
	GetCountByIds(ctx context.Context, ids []uint64) (int64, error)
	GetCountDetailsByIds(ctx context.Context, page int, ids []uint64) (residentEstateModels.ListingDetails, error)
	GetRawEstate(ctx context.Context, estateID uint64) (
		residentEstateModels.ResidentEstateBase, error,
	)
	SaveRawEstate(ctx context.Context, estate *residentEstateModels.ResidentEstateBase) error
	ChangeRaw(ctx context.Context, change residentEstateModels.ResidentEstateChange) error
	ChangeRawGetOld(ctx context.Context, estate residentEstateModels.ResidentEstateChange) (*residentEstateModels.ResidentEstateBase, []residentEstateDomain.ChangedFields, error)
}

type CacheRepository interface {
	GetRawEstate(ctx context.Context, estateID uint64) (
		*residentEstateModels.ResidentEstateBase, error,
	)
	SaveRawEstate(ctx context.Context, estate residentEstateModels.ResidentEstateBase) error
	UpdateRawEstate(ctx context.Context, change residentEstateModels.ResidentEstateChange) error
}
