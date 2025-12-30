package residentEstateService

import (
	"context"

	autoSearchDomain "github.com/SoySergo/backend/internal/modules/autosearch/domain"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	"github.com/paulmach/orb/geojson"
	"go.uber.org/zap"
)

func (s *ResidentEstateServ) ChangePrice(ctx context.Context, estateID uint64, newPrice int) error {

	s.logger.Debug("Start changing price")
	// Отправить на редактирование в бд
	newEstate, changedFileds, err := s.residentEstateRepo.ChangeRawGetOld(ctx, residentEstateModels.ResidentEstateChange{
		ID:    estateID,
		Price: &newPrice,
	})
	if err != nil {
		return nil
	}
	s.logger.Debug("Start unmarshal coordinates")

	// Достать маркеры
	// userMarkers, err := s.markerService.GetMarkersByEstateIDs(ctx, []uint64{estateID})
	// if err != nil {
	// 	s.logger.Error("Error getting markers from change price", zap.Error(err))
	// }

	s.logger.Debug("ChangePrice", zap.Any("object", newEstate))
	coord, err := geojson.UnmarshalGeometry([]byte(newEstate.Location))
	if err != nil {
		s.logger.Error("Error pars coordinates", zap.Error(err))
	}
	s.logger.Debug("Create match criteria")
	matchCriteria := autoSearchDomain.PropertyMatchCriteria{
		ID:             *newEstate.ID,
		CountryID:      newEstate.CountryID,
		RegionID:       newEstate.RegionID,
		ProvinceID:     newEstate.ProvinceID,
		CityID:         newEstate.CityID,
		DistrictID:     newEstate.DistrictID,
		NeighborhoodID: newEstate.NeighborhoodID,
		CategoryID:     newEstate.CategoryID,
		Price:          newEstate.Price,
		Rooms:          newEstate.Rooms,
		Area:           newEstate.Area,
		Coordinates:    geojson.Point(coord.Geometry().Bound().Max), //
	}

	s.logger.Debug("AddInUpdateBuffer")

	s.queueMQ.AddInUpdateBuffer(autoSearchDomain.UpdatedPropertyMatchCriteria{
		PropertyMatchCriteria: matchCriteria,
		Fields:                changedFileds,
	})

	return nil

}
