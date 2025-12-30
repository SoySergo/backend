package residentEstateService

import (
	"context"
	"fmt"

	"github.com/SoySergo/backend/internal/errors"
	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
	filterDTO "github.com/SoySergo/backend/internal/modules/filter/domain/dto"
	location "github.com/SoySergo/backend/internal/modules/location/service"
	markerDomain "github.com/SoySergo/backend/internal/modules/markers/domain"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	"go.uber.org/zap"
)

func (s *ResidentEstateServ) Listing(
	ctx context.Context,
	filters filterDTO.ResidentEstateFilterQuery,
	userID int,
) (
	residentEstateModels.ListingResponse, error) {

	s.logger.Debug("start listing service", zap.Any("filters", filters))

	filterParams, markers := s.prepareRequest(ctx, filters, userID)

	var page int
	if filters.Page == nil {
		page = 1
	} else {
		page = *filters.Page
	}
	s.logger.Debug("start count")

	details, err := s.residentEstateRepo.ListingCount(ctx, *filterParams, page, markers)
	if err != nil {
		return residentEstateModels.ListingResponse{}, err
	}

	// Если объектов нет вообще — ошибка "не найдено"
	if details.Count == 0 {
		return residentEstateModels.ListingResponse{}, errors.NewEmptyResultError("no listings found for the given filters")
	}

	if details.Page > details.TotalPages {
		return residentEstateModels.ListingResponse{
			ListingDetails: details,
			Data:           []residentEstateModels.ResidentEstateListing{},
		}, errors.NewBadRequestError(fmt.Errorf("BAD REQUEST"), "page cannot be greater than total number of pages")
	}

	estates, err := s.residentEstateRepo.Listing(ctx, *filterParams, page, markers)
	if err != nil {
		return residentEstateModels.ListingResponse{
			ListingDetails: details,
			Data:           estates,
		}, err
	}

	var estateIds []uint64
	for _, estate := range estates {
		estateIds = append(estateIds, estate.ID)
	}

	s.logger.Debug("use GetAllMediasResidentEstateListing", zap.Int("len estateIDs", len(estateIds)))

	if s.mediaService == nil {
		s.logger.Error("mediaService is nil")
	}

	medias, err := s.mediaService.GetAllMediasResidentEstateListing(ctx, estateIds)
	if err != nil {
		s.logger.Error("Error get Medias", zap.Error(err))
	}
	s.logger.Debug("add medias to collection estates")

	for i := range estates {
		estates[i].Media = medias[estates[i].ID]
	}

	result := residentEstateModels.ListingResponse{
		ListingDetails: details,
		Data:           estates,
	}

	return result, nil

}

// Метод сервиса для получения данных тайла
func (s *ResidentEstateServ) ListingForTile(
	ctx context.Context,
	filters filterDTO.ResidentEstateFilterQuery,
	z, x, y int,
	userID int,
) ([]byte, error) {

	s.logger.Debug("start listing for tile service",
		zap.Any("filters", filters),
		zap.Int("z", z),
		zap.Int("x", x),
		zap.Int("y", y),
		zap.Int("userID", userID))

	filterParams, markers := s.prepareRequest(ctx, filters, userID)

	tileBounds := location.ZXYToTileBounds(z, x, y)

	if z <= 11 {
		return s.residentEstateRepo.GetResidentEstatesClusteredPBF(
			ctx, tileBounds, *filterParams, markers, z)
	} else {
		return s.residentEstateRepo.GetResidentEstatesPBF(
			ctx, tileBounds, *filterParams, markers)
	}

}

func (s *ResidentEstateServ) GetCount(
	ctx context.Context,
	filters filterDTO.ResidentEstateFilterQuery,
	userID int) (int64, error) {

	s.logger.Debug("start count service")

	filterParams, markers := s.prepareRequest(ctx, filters, userID)

	count, err := s.residentEstateRepo.Count(ctx, *filterParams, markers)
	if err != nil {
		return 0, err
	}

	return count, nil

}

func (s *ResidentEstateServ) GetListByIds(ctx context.Context, page int, lang string, ids []uint64) (residentEstateModels.ListingResponse, error) {
	s.logger.Debug("Start GetCountDetailsByIds", zap.Any("IDs", ids))

	countDetails, err := s.residentEstateRepo.GetCountDetailsByIds(ctx, page, ids)
	if err != nil {
		return residentEstateModels.ListingResponse{}, err
	}

	s.logger.Debug("Start GetListByIds", zap.Int("Count", countDetails.Count))

	if countDetails.Count == 0 {
		s.logger.Debug("Count == 0. Return", zap.Int("Count", countDetails.Count))
		return residentEstateModels.ListingResponse{}, err
	}
	list, err := s.residentEstateRepo.GetListByIds(ctx, lang, page, ids)
	if err != nil {
		return residentEstateModels.ListingResponse{}, err
	}

	return residentEstateModels.ListingResponse{
		ListingDetails: countDetails,
		Data:           list,
	}, nil

}

// prepareRequest Формирую и валидирую фильтры, достаю маркеры если есть
func (s *ResidentEstateServ) prepareRequest(
	ctx context.Context,
	filters filterDTO.ResidentEstateFilterQuery,
	userID int,
) (*filterDomain.ResidentEstateFiltersFool, []*markerDomain.Marker) {
	var geometries []filterDomain.FilterGeometry

	// Обработка фильтров геометрии
	if filters.GeometryIDs != nil {
		s.logger.Debug("ListingForTile", zap.String("filters.Geometry", "!= nil"))
		geoms, err := s.filterGeomService.GetGeometriesByIDs(ctx, filters.GeometryIDs, false)
		if err != nil {
			s.logger.Error("Error getting filters by tile listing", zap.Error(err))
		}
		geometries = append(geometries, geoms...)
	}

	if filters.RawGeometryIDs != nil {
		s.logger.Debug("ListingForTile", zap.String("filters.RawGeometry", "!= nil"))
		geoms, err := s.filterGeomService.GetGeometriesByIDs(ctx, filters.RawGeometryIDs, true)
		if err != nil {
			s.logger.Error("Error getting raw filters by tile listing", zap.Error(err))
		}
		geometries = append(geometries, geoms...)
		s.logger.Debug("ListingForTile", zap.Any("filters.RawGeometry", geoms))
	}

	var markers []*markerDomain.Marker
	if userID != 0 && filters.MarkerType != "" {
		// Получаем маркеры пользователя
		var err error
		markers, err = s.markerService.GetUserMarkers(ctx, userID, filters.MarkerType)
		if err != nil {
			s.logger.Error("Error getting user markers for prepareRequest", zap.Error(err))
		}

	}

	// Преобразуем в domain структуру
	filterParams := filters.ToFoolResidentEs(geometries)
	s.logger.Debug("Listing for tiles", zap.Any("filter", filterParams), zap.Any("markers", markers))

	return &filterParams, markers
}
