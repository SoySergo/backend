package residentEstateService

import (
	"context"

	attributesDomain "github.com/SoySergo/backend/internal/modules/attributes/domain"
	attributesModels "github.com/SoySergo/backend/internal/modules/attributes/domain/models"
	categoryDomain "github.com/SoySergo/backend/internal/modules/category/domain"
	locationModels "github.com/SoySergo/backend/internal/modules/location/domain/models"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	"github.com/paulmach/orb/geojson"
	"go.uber.org/zap"
)

func (s *ResidentEstateServ) GetResidentEstateDetails(ctx context.Context, id uint64, lang string) (*residentEstateModels.ResidentEstateDetailsResponse, error) {

	s.logger.Debug("start service")
	estate, err := s.residentEstateRepo.GetResidentEstateDetailByID(ctx, id, lang)
	if err != nil {
		return nil, err
	}

	category, err := s.categoryService.GetTranslation(ctx, estate.Category.ID, lang)
	if err != nil {
		s.logger.Error("Error getting category",
			zap.Int("CategoryID", estate.Category.ID),
			zap.String("Lang", lang))
	}
	estate.Category = *category

	media, err := s.mediaService.GetAllMediasResidentEstate(ctx, estate.ID)
	if err != nil {
		s.logger.Error("Error getting media",
			zap.Uint64("ResidentEstateID", estate.ID))
	}
	estate.Media = *media

	attrs, err := s.attrService.GetAttributesForEstate(ctx, estate.ID, lang)
	if err != nil {
		s.logger.Error("Error getting attributes", zap.Uint64("ResidentEstateID", estate.ID))
	}

	for _, v := range attrs {

		if v.Type == string(attributesDomain.ATypeCharatacteristics) {
			estate.Characteristics = append(estate.Characteristics, attributesModels.AttributeTranslation{
				ID:       v.ID,
				Language: v.Language,
				Name:     v.Name,
			})
		}
		if v.Type == string(attributesDomain.ATypeAmenities) {
			estate.Amenities = append(estate.Amenities, attributesModels.AttributeTranslation{
				ID:       v.ID,
				Language: v.Language,
				Name:     v.Name,
			})
		}
		if v.Type == string(attributesDomain.ATypeLookTenants) {
			estate.LookTenants = append(estate.LookTenants, attributesModels.AttributeTranslation{
				ID:       v.ID,
				Language: v.Language,
				Name:     v.Name,
			})
		}
	}

	return estate, nil

}

func (s *ResidentEstateServ) GetShortEstateDetails(ctx context.Context, estateID uint64) (
	*residentEstateModels.ResidentEstateShortFullTranslate, error,
) {

	rawEs, err := s.residentEstateRepo.GetRawEstate(ctx, estateID)
	if err != nil {
		s.logger.Error("Not defined raw estate", zap.Error(err))
	}

	result := residentEstateModels.ResidentEstateShortFullTranslate{
		ID:           estateID,
		Price:        rawEs.Price,
		Area:         rawEs.Area,
		Rooms:        rawEs.Rooms,
		Floor:        rawEs.Floor,
		Floors:       rawEs.Floors,
		PreviewMedia: *rawEs.PreviewMedia,
		DateCreate:   rawEs.DateCreate,
		DateUpdate:   rawEs.DateUpdate,
	}

	owner, err := s.ownerService.GetOwner(ctx, rawEs.OwnerID)
	if err != nil {
		return nil, err
	}
	result.Owner = *owner

	categories, err := s.categoryService.GetAllTranslations(ctx, rawEs.CategoryID)
	if err != nil {
		return nil, err
	}
	var categoriesT []categoryDomain.CategoryTranslation
	for lang, value := range categories {
		category := categoryDomain.CategoryTranslation{
			ID:       rawEs.CategoryID,
			Language: lang,
			Name:     value,
		}
		categoriesT = append(categoriesT, category)
	}
	result.Category = categoriesT

	if rawEs.HouseTypeID != nil {
		houseType, err := s.categoryService.GetHouseTypeAllTranslations(ctx, *rawEs.HouseTypeID)
		if err != nil {
			return nil, err
		}
		result.HouseType = houseType
	}

	location, err := s.locationService.GetShortLocationAllTranslations(
		ctx,
		locationModels.InputShortAdmins{
			ProvinceID:   rawEs.ProvinceID,
			CityID:       rawEs.CityID,
			District:     rawEs.DistrictID,
			Neighborhood: rawEs.NeighborhoodID,
		})
	if err != nil {
		return nil, err
	}

	coord, err := geojson.UnmarshalGeometry([]byte(rawEs.Location))
	if err != nil {
		s.logger.Error("Error pars coordinates", zap.Error(err))
	}
	result.Location = locationModels.ShortLocationFullTranslated{
		OutputShortAdmins: *location,
		Street:            rawEs.Street,
		House:             rawEs.House,
		IsHouseVisible:    rawEs.IsHouseVisible,
		Transport:         rawEs.Transport,
		Coordinates:       *coord,
	}

	// var rawMapTitles map[string]string
	// if err := json.Unmarshal(rawEs.Title, &rawMapTitles); err != nil {
	// 	return nil, fmt.Errorf("failed to unmarshal title: %w", err)
	// }

	var titles []attributesModels.AttributeTranslation
	for lang, name := range rawEs.Title {
		titles = append(titles, attributesModels.AttributeTranslation{
			Language: lang,
			Name:     name,
		})
	}
	result.Title = titles

	return &result, nil
}

func (s *ResidentEstateServ) SaveRawEstate(ctx context.Context, estate *residentEstateModels.ResidentEstateBase) error {
	return s.residentEstateRepo.SaveRawEstate(ctx, estate)
}

func (s *ResidentEstateServ) CreateDescription(ctx context.Context, estateID uint64, lang string, description *string) error {

	return s.residentEstateRepo.CreateDescription(ctx, estateID, lang, description)
}
