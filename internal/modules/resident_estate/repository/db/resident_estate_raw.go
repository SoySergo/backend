package residentEstateRepoDB

import (
	"context"

	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
)

func (r *ResidentEstateRepo) GetRawEstate(ctx context.Context, estateID uint64) (
	residentEstateModels.ResidentEstateBase, error,
) {

	cached, err := r.cacheRepo.GetRawEstate(ctx, estateID)
	if err != nil {
		return residentEstateModels.ResidentEstateBase{}, err
	}
	return *cached, nil
}

func (r *ResidentEstateRepo) SaveRawEstate(ctx context.Context, estate *residentEstateModels.ResidentEstateBase) error {
	err := r.cacheRepo.SaveRawEstate(ctx, *estate)
	if err != nil {
		return err
	}
	return nil
}
