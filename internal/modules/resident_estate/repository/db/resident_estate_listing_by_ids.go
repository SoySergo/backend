package residentEstateRepoDB

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	attributesModels "github.com/SoySergo/backend/internal/modules/attributes/domain/models"
	categoryDomain "github.com/SoySergo/backend/internal/modules/category/domain"
	locationModels "github.com/SoySergo/backend/internal/modules/location/domain/models"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	"github.com/SoySergo/backend/internal/translator"

	"github.com/paulmach/orb/geojson"
	"go.uber.org/zap"
)

func (r *ResidentEstateRepo) GetListByIds(ctx context.Context, lang string, page int, ids []uint64) (
	[]residentEstateModels.ResidentEstateListing, error) {

	r.logger.Debug("Start GetListByIds repository")
	if lang == "" {
		lang = "es"
	}
	if page <= 0 {
		page = 1
	}
	limit := 30
	offset := (page - 1) * limit

	mainQuery := buildMainQuery(lang, "resident_estate")
	where := "WHERE re.id = ANY($1)"
	finalQuery := mainQuery + " " + where + " LIMIT $2 OFFSET $3"

	r.logger.Debug("GetListByIds Repository",
		zap.String("Query", finalQuery),
		zap.Any("IDs", ids),
		zap.Int("Limit", limit),
		zap.Int("Offset", offset))
	rows, err := r.db.Pool.Query(ctx, finalQuery, ids, limit, offset)
	if err != nil {
		r.logger.Error("Failed to execute query", zap.Error(err))
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()
	var result []residentEstateModels.ResidentEstateListing

	r.logger.Debug("Repository", zap.Any("Rows", rows))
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

	testIds := []uint64{}
	for _, v := range result {
		testIds = append(testIds, v.ID)
	}

	r.logger.Debug("finish resident estate listing",
		zap.Int("count listing", len(result)),
		zap.Any("IDs", testIds))

	// Создаем map[uint64]int, где ключ — estate_id, а значение — его индекс в исходном списке ids
	idIndexMap := make(map[uint64]int, len(ids))
	for idx, id := range ids {
		idIndexMap[id] = idx
	}

	// Сортируем срез result на основе порядка в ids
	sort.SliceStable(result, func(i, j int) bool {
		return idIndexMap[result[i].ID] < idIndexMap[result[j].ID]
	})
	r.logger.Debug("finish sorting resident estate listing")

	return result, nil
}
