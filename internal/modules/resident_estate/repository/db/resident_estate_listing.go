package residentEstateRepoDB

import (
	"context"
	"fmt"
	"time"

	"github.com/SoySergo/backend/internal/errors"

	attributesModels "github.com/SoySergo/backend/internal/modules/attributes/domain/models"
	categoryDomain "github.com/SoySergo/backend/internal/modules/category/domain"
	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
	locationModels "github.com/SoySergo/backend/internal/modules/location/domain/models"
	markerDomain "github.com/SoySergo/backend/internal/modules/markers/domain"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/paulmach/orb/geojson"
	"go.uber.org/zap"
)

// Обновленная функция Listing
func (r *ResidentEstateRepo) Listing(
	ctx context.Context,
	filters filterDomain.ResidentEstateFiltersFool,
	page int,
	markers []*markerDomain.Marker,
) (
	[]residentEstateModels.ResidentEstateListing,
	error) {

	r.logger.Debug("start listing repo")

	// Устанавливаем язык по умолчанию
	lang := filters.Lang
	if lang == "" {
		lang = "es"
	}
	r.logger.Debug("check lang")

	// Строим фильтры и пагинацию
	qb := buildFilters(r.logger, filters, markers)
	qb.setPagination(page, 30)

	// Строим части запроса
	whereClause := qb.GetWhereClause()
	orderBy := buildOrderBy(filters.Sort, filters.SortOrder)
	limitOffset := qb.GetLimitOffsetClause()

	// Собираем CTE запрос
	cteQuery := fmt.Sprintf(buildCTEQuery(), whereClause, orderBy, limitOffset)
	mainQuery := buildMainQuery(lang, "filtered_estates")

	// Финальный запрос
	finalQuery := cteQuery + mainQuery + " ORDER BY re.date_create DESC"

	args := qb.GetArgs()

	r.logger.Debug("Query Listing", zap.String("Query", finalQuery), zap.Any("Args", args))

	// Выполняем запрос
	rows, err := r.db.Pool.Query(ctx, finalQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	var result []residentEstateModels.ResidentEstateListing

	for rows.Next() {
		item := residentEstateModels.ResidentEstateListing{
			HouseType: &categoryDomain.TranslateHouseType{},
			Location: locationModels.ShortLocation{
				Province:     translator.TranslationField{},
				City:         translator.TranslationField{},
				District:     &locationModels.AddressField{},
				Neighborhood: &locationModels.AddressField{},
			},
			Title: attributesModels.AttributeTranslation{},
		}

		var cityLang, cityTName *string
		var cityName string
		var ownerID *int
		var ownerName, ownerCompanyName string
		var ownerIsOwner bool
		var categoryID int
		var categoryOriginal, categoryLanguage, categoryName string
		var houseTypeID *int
		var houseTypeLanguage, houseTypeName, houseTypeDescription *string
		var coordinatesJSON string
		var titleName string
		var dateUpdate *time.Time

		err := rows.Scan(
			&item.ID,
			&ownerID,
			&ownerName,
			&ownerIsOwner,
			&ownerCompanyName,
			&categoryID,
			&categoryOriginal,
			&categoryLanguage,
			&categoryName,
			&houseTypeID,
			&houseTypeLanguage,
			&houseTypeName,
			&houseTypeDescription,
			&item.Location.Province.ID,
			&item.Location.Province.Language,
			&item.Location.Province.Name,
			&item.Location.City.ID,
			&cityName,
			&cityLang,
			&cityTName,
			&item.Location.District.ID,
			&item.Location.District.Name,
			&item.Location.Neighborhood.ID,
			&item.Location.Neighborhood.Name,
			&item.Location.Street,
			&item.Location.House,
			&item.Location.IsHouseVisible,
			&item.Location.Transport,
			&coordinatesJSON,
			&titleName,
			&item.Price,
			&item.Area,
			&item.Rooms,
			&item.Floor,
			&item.Floors,
			&item.PreviewMedia,
			&item.DateCreate,
			&dateUpdate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		// Обработка city данных
		if cityLang != nil {
			item.Location.City.Language = *cityLang
		} else {
			item.Location.City.Language = "es"
		}
		if cityTName != nil {
			item.Location.City.Name = *cityTName
		} else {
			item.Location.City.Name = cityName
		}

		// Заполняем структуры
		item.Owner = userDomain.OwnerShortInfo{
			ID:          ownerID,
			Name:        ownerName,
			IsOwner:     ownerIsOwner,
			CompanyName: ownerCompanyName,
		}

		item.Category = categoryDomain.CategoryTranslation{
			ID:       categoryID,
			Language: categoryLanguage,
			Name:     categoryName,
		}

		if houseTypeID != nil && houseTypeLanguage != nil && houseTypeName != nil && houseTypeDescription != nil {
			item.HouseType = &categoryDomain.TranslateHouseType{
				HouseTypeID: *houseTypeID,
				Language:    *houseTypeLanguage,
				Name:        *houseTypeName,
				Description: *houseTypeDescription,
			}
		}

		item.Title = attributesModels.AttributeTranslation{
			Language: lang,
			Name:     titleName,
		}

		item.DateUpdate = dateUpdate

		geom, err := geojson.UnmarshalGeometry([]byte(coordinatesJSON))
		if err != nil {
			r.logger.Error("Failed to unmarshal geometry", zap.Error(err))
			return nil, errors.NewInternalError(err, "failed to unmarshal geometry to GeoJSON")
		}

		item.Location.Coordinates = *geom
		result = append(result, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	r.logger.Debug("finish resident estate listing", zap.Int("count listing", len(result)))

	return result, nil
}
