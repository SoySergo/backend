package residentEstateRepoDB

import (
	"context"
	"fmt"

	"github.com/SoySergo/backend/internal/errors"
	categoryDomain "github.com/SoySergo/backend/internal/modules/category/domain"
	locationModels "github.com/SoySergo/backend/internal/modules/location/domain/models"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/paulmach/orb/geojson"
	"go.uber.org/zap"
)

func (r *ResidentEstateRepo) GetResidentEstateDetailByID(ctx context.Context, id uint64, lang string) (*residentEstateModels.ResidentEstateDetailsResponse, error) {

	query := fmt.Sprintf(`
	SELECT 
		re.id AS id,
		o.id AS owner_id,
		o.name AS owner_name,
		o.is_owner AS is_owner,
		o.company_name AS company_name,
		ap.id AS province_id,
		ap.language AS province_language,
		ap.name AS province_name,
		re.city_id AS city_id,
		ac.language AS city_language,
		ac.name AS city_name,
		aco.name AS city_original_name,
		ad.id AS district_id,
		ad.name AS district_name,
		an.id AS neighborhood_id,
		an.name AS neighborhood_name,
		re.street,
		re.is_house_visible,
		re.transport,
		ST_AsGeoJSON(re.location) as coordinates,
		slug,
		seo.language AS seo_language,
		seo.title AS seo_title,
		seo.description AS seo_description,
		re.category_id AS category_id,
		-- ct.name AS category_name,
		-- ct.language AS category_language,
		re.title->>'%s',
		re.price,
		re.area,
		re.rooms,
		re.floor,
		re.floors,
		re.house_type_id AS house_type_id,
		des_o.name AS description_original,
		dt.language AS description_language,
		dt.name AS description_name,
		re.date_create,
		re.date_update
		FROM resident_estate re
		LEFT JOIN estate_owner AS o ON o.id = re.owner_id
		LEFT JOIN translate_administrative AS ap 
			ON ap.administrative_id = re.province_id AND 
			ap.language = $2
		LEFT JOIN translate_administrative AS ac 
			ON ac.administrative_id = re.city_id AND 
			ac.language = $2
		LEFT JOIN administrative AS aco ON aco.id = re.city_id
		LEFT JOIN administrative AS ad ON ad.id = re.district_id
		LEFT JOIN administrative AS an ON an.id = re.neighborhood_id
		-- LEFT JOIN translate_categories AS ct 
		-- 	ON ct.category_id = re.category_id AND 
		-- 	ct.language = $2
		-- LEFT JOIN translate_house_type AS ht 
		-- 	ON ht.house_type_id = re.house_type_id AND 
		-- 	ht.language = $2
		-- LEFT JOIN house_type AS hto 
		-- 	ON hto.id = re.house_type_id
		LEFT JOIN resident_estate_description_translate AS des_o 
			ON des_o.resident_estate_id = re.id AND 
			des_o.language = 'es'
		LEFT JOIN resident_estate_description_translate AS dt 
			ON dt.resident_estate_id = re.id AND 
			dt.language = $2
		LEFT JOIN seo_estate AS seo 
			ON seo.resident_estate_id = re.id AND 
			seo.language = $2


		WHERE re.id = $1 LIMIT 1

	`, lang)

	// Если нет перевода города ошибка
	var residentEstate residentEstateModels.ResidentEstateDetailsResponse
	var coordinatesStr []byte
	var descriptionOriginal string
	var cityOriginal, cityTranslate, cityLang *string
	var descrTranslate, descrLang *string
	var houseTypeID int

	// var descriptionTranslated residentEstateModels.EstateDescriptionTranslate
	residentEstate.Owner = userDomain.OwnerShortInfo{}
	residentEstate.Location = locationModels.ShortLocation{}
	residentEstate.Location.Province = translator.TranslationField{}
	residentEstate.Location.City = translator.TranslationField{}
	residentEstate.Location.District = &locationModels.AddressField{}
	residentEstate.Location.Neighborhood = &locationModels.AddressField{}
	residentEstate.Category = categoryDomain.CategoryTranslation{}
	// residentEstate.HouseType = categoryDomain.TranslateHouseType{}
	residentEstate.Seo = residentEstateModels.SEOEstate{}

	err := r.db.Pool.QueryRow(ctx, query, id, lang).Scan(
		&residentEstate.ID,
		&residentEstate.Owner.ID,
		&residentEstate.Owner.Name,
		&residentEstate.Owner.IsOwner,
		&residentEstate.Owner.CompanyName,
		&residentEstate.Location.Province.ID,
		&residentEstate.Location.Province.Language,
		&residentEstate.Location.Province.Name,
		&residentEstate.Location.City.ID,
		&cityLang,
		&cityTranslate,
		&cityOriginal,
		&residentEstate.Location.District.ID,
		&residentEstate.Location.District.Name,
		&residentEstate.Location.Neighborhood.ID,
		&residentEstate.Location.Neighborhood.Name,
		&residentEstate.Location.Street,
		&residentEstate.Location.IsHouseVisible,
		&residentEstate.Location.Transport,
		&coordinatesStr,
		&residentEstate.Slug,
		&residentEstate.Seo.Language,
		&residentEstate.Seo.Title,
		&residentEstate.Seo.Description,
		&residentEstate.Category.ID,
		// &residentEstate.Category.Name,
		// &residentEstate.Category.Language,
		&residentEstate.Title,
		&residentEstate.Price,
		&residentEstate.Area,
		&residentEstate.Rooms,
		&residentEstate.Floor,
		&residentEstate.Floors,
		&houseTypeID,
		// &residentEstate.HouseType.Language,
		// &residentEstate.HouseType.Name,
		// &residentEstate.HouseType.Description,
		&descriptionOriginal,
		&descrLang,
		&descrTranslate,
		&residentEstate.DateCreate,
		&residentEstate.DateUpdate,
	)
	if err != nil {
		return nil, errors.NewDatabaseError(err, "Get resident estate by id").WithDetails(map[string]uint64{"id": id})
	}

	geom, err := geojson.UnmarshalGeometry([]byte(coordinatesStr))
	if err != nil {
		r.logger.Error("Failed to unmarshal geometry", zap.Error(err))
		return nil, errors.NewInternalError(err, "failed to unmarshal geometry to GeoJSON")
	}
	residentEstate.Location.Coordinates = *geom

	if cityLang != nil && cityTranslate != nil {
		residentEstate.Location.City.Language = *cityLang
		residentEstate.Location.City.Name = *cityTranslate
	} else {
		residentEstate.Location.City.Language = "es"
		residentEstate.Location.City.Name = *cityOriginal
	}

	if descrLang != nil && descrTranslate != nil {
		residentEstate.Description.Language = *descrLang
		residentEstate.Description.Name = *descrTranslate
	} else {
		residentEstate.Description.Language = "es"
		residentEstate.Description.Name = descriptionOriginal
	}

	if houseTypeID != 0 {
		residentEstate.HouseType = &categoryDomain.TranslateHouseType{}
		residentEstate.HouseType.HouseTypeID = houseTypeID
	}

	return &residentEstate, nil
}
