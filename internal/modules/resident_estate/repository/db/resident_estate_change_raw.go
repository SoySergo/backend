package residentEstateRepoDB

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	residentEstateDomain "github.com/SoySergo/backend/internal/modules/resident_estate/domain"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	"go.uber.org/zap"
)

func (r *ResidentEstateRepo) ChangeRaw(ctx context.Context, estate residentEstateModels.ResidentEstateChange) error {
	if estate.ID == 0 {
		r.logger.Error("empty estate ID")
		return fmt.Errorf("empty estate ID")
	}

	setClauses := []string{}
	args := []interface{}{}
	argPos := 1

	// Утилита для добавления в SET
	add := func(column string, value interface{}) {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", column, argPos))
		args = append(args, value)
		argPos++
	}

	// Проверка и добавление только непустых значений
	if estate.OwnerID != nil {
		add("owner_id", *estate.OwnerID)
	}
	if estate.CategoryID != nil {
		add("category_id", *estate.CategoryID)
	}
	if estate.CountryID != nil {
		add("country_id", *estate.CountryID)
	}
	if estate.RegionID != nil {
		add("region_id", *estate.RegionID)
	}
	if estate.ProvinceID != nil {
		add("province_id", *estate.ProvinceID)
	}
	if estate.CityID != nil {
		add("city_id", *estate.CityID)
	}
	if estate.DistrictID != nil {
		add("district_id", *estate.DistrictID)
	}
	if estate.NeighborhoodID != nil {
		add("neighborhood_id", *estate.NeighborhoodID)
	}
	if estate.Street != nil {
		add("street", *estate.Street)
	}
	if estate.House != nil {
		add("house", *estate.House)
	}
	if estate.IsHouseVisible != nil {
		add("is_house_visible", *estate.IsHouseVisible)
	}
	if estate.Transport != nil {
		add("transport", *estate.Transport)
	}
	if estate.Location != nil {
		add("location", *estate.Location) // string in WKT or GeoJSON
	}
	if estate.Slug != nil {
		add("slug", *estate.Slug)
	}
	if estate.Title != nil {
		add("title", *estate.Title)
	}
	if estate.Price != nil {
		add("price", *estate.Price)
	}
	if estate.Area != nil {
		add("area", *estate.Area)
	}
	if estate.Rooms != nil {
		add("rooms", *estate.Rooms)
	}
	if estate.Floor != nil {
		add("floor", *estate.Floor)
	}
	if estate.Floors != nil {
		add("floors", *estate.Floors)
	}
	if estate.HouseTypeID != nil {
		add("house_type_id", *estate.HouseTypeID)
	}
	if estate.PreviewMedia != nil {
		add("preview_media", *estate.PreviewMedia)
	}

	// Обновляем поле времени
	add("date_update", time.Now())

	if len(setClauses) == 0 {
		r.logger.Warn("no fields to update", zap.Uint64("estate_id", estate.ID))
		return nil
	}

	query := fmt.Sprintf(`
		UPDATE resident_estate 
		SET %s 
		WHERE id = $%d 
		RETURNING 
			id, owner_id, category_id, country_id, region_id, province_id, city_id, district_id, neighborhood_id,
			street, house, is_house_visible, transport, ST_AsText(location) as location, slug, title, price, area,
			rooms, floor, floors, house_type_id, preview_media, date_update
	`, strings.Join(setClauses, ", "), argPos)

	args = append(args, estate.ID)

	row := r.db.Pool.QueryRow(ctx, query, args...)

	var result residentEstateModels.ResidentEstateBase

	err := row.Scan(
		&result.ID, &result.OwnerID, &result.CategoryID, &result.CountryID, &result.RegionID,
		&result.ProvinceID, &result.CityID, &result.DistrictID, &result.NeighborhoodID,
		&result.Street, &result.House, &result.IsHouseVisible, &result.Transport, &result.Location,
		&result.Slug, &result.Title, &result.Price, &result.Area, &result.Rooms,
		&result.Floor, &result.Floors, &result.HouseTypeID, &result.PreviewMedia, &result.DateUpdate,
	)
	if err != nil {
		r.logger.Error("failed to scan updated estate", zap.Error(err))
		return err
	}

	if err := r.cacheRepo.UpdateRawEstate(ctx, estate); err != nil {
		if errors.Is(err, errors.ErrEmptyResult) {
			if err := r.cacheRepo.SaveRawEstate(ctx, result); err != nil {
				r.logger.Error("failed to save updated estate in cache", zap.Error(err))
				return err
			}
		} else {
			return err
		}
	}
	return nil
}

func (r *ResidentEstateRepo) ChangeRawGetOld(ctx context.Context, estate residentEstateModels.ResidentEstateChange) (*residentEstateModels.ResidentEstateBase, []residentEstateDomain.ChangedFields, error) {
	if estate.ID == 0 {
		r.logger.Error("empty estate ID")
		return nil, nil, fmt.Errorf("empty estate ID")
	}

	old, _ := r.cacheRepo.GetRawEstate(ctx, estate.ID)
	r.logger.Debug("get old in cache", zap.Any("old", old))
	if old == nil {
		var err error
		old, err = r.checkDb(ctx, estate.ID)
		if err != nil {
			return nil, nil, err
		}
		r.logger.Debug("get old in db", zap.Any("old", old))
	}

	setClauses := []string{}
	args := []interface{}{}
	argPos := 1
	changed := []residentEstateDomain.ChangedFields{}

	addWithOld := func(field string, oldVal, newVal interface{}) {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", field, argPos))
		args = append(args, newVal)
		argPos++
		changed = append(changed, residentEstateDomain.ChangedFields{
			Old: residentEstateDomain.ChangedField{Field: field, Value: fmt.Sprintf("%v", oldVal)},
			New: residentEstateDomain.ChangedField{Field: field, Value: fmt.Sprintf("%v", newVal)},
		})
	}

	add := func(column string, value interface{}) {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", column, argPos))
		args = append(args, value)
		argPos++
	}

	// 2. Сравниваем каждое поле
	if estate.OwnerID != nil {
		add("owner_id", *estate.OwnerID)
	}
	if estate.CategoryID != nil {
		add("category_id", *estate.CategoryID)
	}
	if estate.CountryID != nil {
		add("country_id", *estate.CountryID)
	}
	if estate.RegionID != nil {
		add("region_id", *estate.RegionID)
	}
	if estate.ProvinceID != nil {
		add("province_id", *estate.ProvinceID)
	}
	if estate.CityID != nil {
		add("city_id", *estate.CityID)
	}
	if estate.DistrictID != nil {
		add("district_id", *estate.DistrictID)
	}
	if estate.NeighborhoodID != nil {
		add("neighborhood_id", *estate.NeighborhoodID)
	}
	if estate.Street != nil {
		add("street", *estate.Street)
	}
	if estate.House != nil {
		add("house", *estate.House)
	}
	if estate.IsHouseVisible != nil {
		add("is_house_visible", *estate.IsHouseVisible)
	}
	if estate.Transport != nil {
		add("transport", *estate.Transport)
	}
	if estate.Location != nil {
		add("location", *estate.Location) // string in WKT or GeoJSON
	}
	if estate.Slug != nil {
		add("slug", *estate.Slug)
	}
	if estate.Title != nil {
		add("title", *estate.Title)
	}
	if estate.Price != nil && old.Price != *estate.Price {
		addWithOld("price", old.Price, *estate.Price)
	}
	if estate.Area != nil && old.Area != *estate.Area {
		addWithOld("area", old.Area, *estate.Area)
	}
	if estate.Rooms != nil && old.Rooms != *estate.Rooms {
		addWithOld("rooms", old.Rooms, *estate.Rooms)
	}
	if estate.Floor != nil && old.Floor != *estate.Floor {
		addWithOld("floor", old.Floor, *estate.Floor)
	}
	if estate.Floors != nil && !equalPtrInt(old.Floors, estate.Floors) {
		addWithOld("floors", old.Floors, estate.Floors)
	}
	if estate.HouseTypeID != nil && !equalPtrInt(old.HouseTypeID, estate.HouseTypeID) {
		addWithOld("house_type_id", old.HouseTypeID, estate.HouseTypeID)
	}
	if estate.PreviewMedia != nil && !equalPtrStr(old.PreviewMedia, estate.PreviewMedia) {
		addWithOld("preview_media", old.PreviewMedia, *estate.PreviewMedia)
	}

	// Обновляем дату
	add("date_update", old.DateUpdate)

	if len(setClauses) == 0 {
		r.logger.Warn("no changes", zap.Uint64("estate_id", estate.ID))
		return nil, nil, nil
	}

	query := fmt.Sprintf(`
		UPDATE resident_estate 
		SET %s 
		WHERE id = $%d 
		RETURNING 
			id, owner_id, category_id, country_id, region_id, province_id, city_id, district_id, neighborhood_id,
			street, house, is_house_visible, transport, ST_AsGeoJSON(location) as location, slug, title, price, area,
			rooms, floor, floors, house_type_id, preview_media, date_update
	`, strings.Join(setClauses, ", "), argPos)

	args = append(args, estate.ID)

	row := r.db.Pool.QueryRow(ctx, query, args...)

	var result residentEstateModels.ResidentEstateBase

	err := row.Scan(
		&result.ID, &result.OwnerID, &result.CategoryID, &result.CountryID, &result.RegionID,
		&result.ProvinceID, &result.CityID, &result.DistrictID, &result.NeighborhoodID,
		&result.Street, &result.House, &result.IsHouseVisible, &result.Transport, &result.Location,
		&result.Slug, &result.Title, &result.Price, &result.Area, &result.Rooms,
		&result.Floor, &result.Floors, &result.HouseTypeID, &result.PreviewMedia, &result.DateUpdate,
	)
	if err != nil {
		r.logger.Error("failed to scan updated estate", zap.Error(err))
		return nil, changed, err
	}

	if err := r.cacheRepo.UpdateRawEstate(ctx, estate); err != nil {
		if errors.Is(err, errors.ErrEmptyResult) {
			if err := r.cacheRepo.SaveRawEstate(ctx, result); err != nil {
				r.logger.Error("failed to save updated estate in cache", zap.Error(err))
				return &result, changed, err
			}
		} else {
			r.logger.Error("Error not defined", zap.Error(err))
			return &result, changed, err
		}
	}

	return &result, changed, nil
}

func (r *ResidentEstateRepo) checkDb(ctx context.Context, estateID uint64) (*residentEstateModels.ResidentEstateBase, error) {
	// 1. Загружаем старое значение
	var old residentEstateModels.ResidentEstateBase
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, owner_id, category_id, country_id, region_id, province_id, city_id, district_id, neighborhood_id,
			   street, house, is_house_visible, transport, ST_AsGeoJSON(location), slug, title, price, area,
			   rooms, floor, floors, house_type_id, preview_media, date_update
		FROM resident_estate
		WHERE id = $1
	`, estateID).Scan(
		&old.ID, &old.OwnerID, &old.CategoryID, &old.CountryID, &old.RegionID,
		&old.ProvinceID, &old.CityID, &old.DistrictID, &old.NeighborhoodID,
		&old.Street, &old.House, &old.IsHouseVisible, &old.Transport, &old.Location,
		&old.Slug, &old.Title, &old.Price, &old.Area, &old.Rooms,
		&old.Floor, &old.Floors, &old.HouseTypeID, &old.PreviewMedia, &old.DateUpdate,
	)
	if err != nil {
		r.logger.Error("failed to load current estate", zap.Error(err))
		return nil, err
	}

	return &old, nil
}

func equalPtrStr(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func equalPtrInt(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
