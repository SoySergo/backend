package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/SoySergo/backend/config"
	"github.com/SoySergo/backend/internal/modules/attributes"
	attributeDomain "github.com/SoySergo/backend/internal/modules/attributes/domain"
	category "github.com/SoySergo/backend/internal/modules/category/service"
	locationDomain "github.com/SoySergo/backend/internal/modules/location/domain"
	location "github.com/SoySergo/backend/internal/modules/location/service"
	residentEstateDto "github.com/SoySergo/backend/internal/modules/resident_estate/api/dto"
	"github.com/SoySergo/backend/internal/modules/resident_estate/domain"
	residentEstateRepoDB "github.com/SoySergo/backend/internal/modules/resident_estate/repository/db"
	userDto "github.com/SoySergo/backend/internal/modules/user/api/dto"
	user "github.com/SoySergo/backend/internal/modules/user/service"
	"github.com/SoySergo/backend/internal/queue"
	"github.com/SoySergo/backend/internal/utils"
	"github.com/gosimple/slug"
	"github.com/paulmach/orb/geojson"
	"github.com/sony/sonyflake"
	"go.uber.org/zap"
)

type ParseResidentEstateService interface {
	ProcessData(ctx context.Context, data []residentEstateDto.ResidentEstateInputFromParse)
	SaveBatch(ctx context.Context, objects []domain.ResidentEstatePrepare) error
}

type ParseResidentEstate struct {
	residentEstateRepo residentEstateRepoDB.ResidentEstateRepository
	logger             *zap.Logger
	queue              queue.Queues
	ownerService       user.OwnerService
	attrService        attributes.AttributesService
	locationService    location.LocationService
	categoryService    category.CategoryService
}

func NewParseResidentEstateService(
	logger *zap.Logger,
	queue queue.Queues,
	residentEstateRepo residentEstateRepoDB.ResidentEstateRepository,
	ownerService user.OwnerService,
	attrService attributes.AttributesService,
	locationService location.LocationService,
	categoryService category.CategoryService,
) ParseResidentEstateService {
	return &ParseResidentEstate{
		logger:             logger,
		queue:              queue,
		residentEstateRepo: residentEstateRepo,
		ownerService:       ownerService,
		attrService:        attrService,
		locationService:    locationService,
		categoryService:    categoryService,
	}
}

func (s *ParseResidentEstate) ProcessData(
	ctx context.Context,
	data []residentEstateDto.ResidentEstateInputFromParse,
) {

	s.logger.Debug("Log in ProcessData")
	var sf = sonyflake.NewSonyflake(sonyflake.Settings{})

	var owners []userDto.OwnerEstateCreate
	var prepareEstates []domain.ResidentEstatePrepare

	//attributes Хранят в ключе тип и имя (characteristics name)
	// а в значении слайс айдишников объекта
	attributes := make(map[attributeDomain.AttributeTypeName][]uint64)
	locationPoints := make(map[uint64]geojson.Point)

	for _, item := range data {
		// Создание ID объекта недвижимости
		id, err := sf.NextID()
		if err != nil {
			s.logger.Error("error generate ID", zap.Error(err))
			continue
		}

		owner := userDto.OwnerEstateCreate{
			EstateID: id,
			Owner: userDto.Owner{
				Name:        item.Owner.Name,
				IsOwner:     item.Owner.IsOwner,
				CompanyName: item.Owner.CompanyName,
				Phone:       item.Owner.Phone,
			},
		}
		owners = append(owners, owner)

		if item.Characteristics != nil {
			for _, v := range *item.Characteristics {
				attrKey := attributeDomain.AttributeTypeName{Type: "chatacteristics", Name: v}
				attributes[attrKey] = append(attributes[attrKey], id)
			}
		}

		if item.Amenities != nil {
			for _, v := range *item.Amenities {
				attrKey := attributeDomain.AttributeTypeName{Type: "amenities", Name: v}
				attributes[attrKey] = append(attributes[attrKey], id)
			}
		}

		if item.LookTenants != nil {
			for _, v := range *item.LookTenants {
				attrKey := attributeDomain.AttributeTypeName{Type: "lookTenants", Name: v}
				attributes[attrKey] = append(attributes[attrKey], id)
			}
		}
		// Проверка наличия координат
		if len(item.Address.Coordinates) != 2 {
			s.logger.Warn("Missing or invalid coordinates for item", zap.Uint64("id", id))
			continue
		}

		locationPoints[id] = item.Address.Coordinates

		// Создаем заготовку для объекта недвижимости
		estate := domain.ResidentEstatePrepare{
			Id: id,
			// OwnerID будет установлен позже
			CategoryID:     item.CategoryID,
			Street:         &item.Address.Street,
			House:          &item.Address.House,
			IsHouseVisible: item.Address.IsHouseVisible,
			Location:       item.Address.Coordinates,
			Price:          item.Price,
			Area:           item.Area,
			Rooms:          item.Rooms,
			Floor:          item.Floor,
			Floors:         item.Floors,
			HouseTypeId:    item.HouseTypeId,
			Link:           item.Link,
			Media:          item.Media,
			Description:    "",
		}
		estate.CreateDate()

		prepareEstates = append(prepareEstates, estate)
	}

	estateAttrs, err := s.attrService.MapIdsAttributesProcessing(ctx, attributes)
	if err != nil {
		s.logger.Error("Error processing GetOrCreateAttributes", zap.Error(err))
		return
	}

	locationResults, err := s.locationService.BatchReverseWithIDs(ctx, locationPoints)
	if err != nil {
		s.logger.Error("Error reverse", zap.Error(err))
		return
	}

	cities := make(map[int]string)

	for _, v := range locationResults {
		if v.City != nil && v.CityID != nil {
			cities[*v.CityID] = *v.City
		}
	}

	tranletedCities, err := s.locationService.AdministrativeBatchTranslations(ctx, cities)
	if err != nil {
		s.logger.Error("Error get translations", zap.Error(err))
	}

	attrIDs := make(map[int]struct{})

	for _, attr := range estateAttrs {
		for _, a := range attr {
			attrIDs[a] = struct{}{}
		}
	}

	transletedAttrs, err := s.attrService.GetTranslationsWithIDs(ctx, attrIDs, nil)
	if err != nil {
		s.logger.Error("error in GetTranslationsAttributesWithIDS", zap.Error(err))
	}

	// Получаем или создаем владельцев
	estateToOwnerMap, err := s.ownerService.GetOrCreateOwners(ctx, owners)
	if err != nil {
		s.logger.Error("error processing owners", zap.Error(err))
		return
	}

	s.logger.Debug("owner is okay")

	for i := range prepareEstates {
		estateId := prepareEstates[i].Id

		// Устанавливаем OwnerID для каждого объекта недвижимости
		if ownerID, exists := estateToOwnerMap[estateId]; exists {
			prepareEstates[i].OwnerID = ownerID
			s.logger.Debug("Owner Found for Estate",
				zap.Uint64("EstateID: ", estateId),
				zap.Uint64("OwnerID: ", ownerID),
			)
		} else {
			s.logger.Debug("Owner Not Found for Estate",
				zap.Uint64("EstateID: ", estateId),
				zap.Uint64("OwnerID: ", ownerID),
			)
		}

		// Вставляем IDs локаций для текущего объекта
		locationData, exists := locationResults[estateId]
		if !exists {
			s.logger.Warn("No location data found for estate",
				zap.Uint64("estateId", estateId))
			continue
		}

		// Добавляем ID локаций с проверкой на nil
		if locationData.CountryID != nil {
			prepareEstates[i].CountryID = *locationData.CountryID
		} else {
			continue
		}

		if locationData.RegionID != nil {
			prepareEstates[i].RegionID = *locationData.RegionID
		} else {
			continue
		}

		if locationData.ProvinceID != nil {
			prepareEstates[i].ProvinceID = *locationData.ProvinceID
		} else {
			continue
		}

		if locationData.CityID != nil {
			prepareEstates[i].CityID = *locationData.CityID
		} else {
			continue
		}

		if locationData.DistrictID != nil {
			prepareEstates[i].DistrictID = *locationData.DistrictID
		}

		if locationData.NeighborhoodID != nil {
			prepareEstates[i].NeighborhoodID = *locationData.NeighborhoodID
		}

		// Прикрепляем ids атрибутов
		attrIds := estateAttrs[estateId]
		prepareEstates[i].AttributeIDS = attrIds

		s.logger.Debug("Calling createTitle", zap.Uint64("estateId", prepareEstates[i].Id))

		s.createSlug(&prepareEstates[i], locationData)
		err := s.createTitle(ctx, &prepareEstates[i], locationData, tranletedCities)
		if err != nil {
			continue
		}

		// seoTitle, seoDescrption, err := s.buildSeo(ctx, prepareEstates[i], locationData, tranletedCities, transletedAttrs)
		// if err != nil {

		// }
		seoTitles := s.generateSeoTitles(
			locationData,
			tranletedCities,
			prepareEstates[i].CategoryID)

		seoDescriptions := s.generateSeoDescription(
			locationData,
			tranletedCities,
			transletedAttrs,
			prepareEstates[i])

		prepareEstates[i].SeoTitles = seoTitles
		prepareEstates[i].SeoDescriptions = seoDescriptions

		s.logger.Debug(
			"Add to queue SaveResidentQueue",
			zap.Int("estateID: ", int(prepareEstates[i].Id)))

		s.queue.SaveResidentQueue <- prepareEstates[i]

	}

	// TODO: Build seo (batch)

	// TODO: Final update (create: date_time)

	// TODO: Save all to cache (background: collect objects,
	// every 10 minutes or > 50 elements -> save batch )

	// TODO: Test sender (logger)

}

func (s *ParseResidentEstate) createSlug(estate *domain.ResidentEstatePrepare, location locationDomain.ReversLocationRaw) {
	var parts []string

	// Словарь соответствия категорий
	categoryMap := map[int]string{
		1: "apartment",
		2: "house",
		3: "room",
	}

	if category, ok := categoryMap[estate.CategoryID]; ok {
		parts = append(parts, category)
	}

	parts = append(parts, fmt.Sprintf("price=%v", estate.Price))

	// Добавляем доступные части локации
	if location.City != nil {
		parts = append(parts, *location.City)
	}

	base := strings.ToLower(strings.Join(parts, "-"))
	result := slug.Make(fmt.Sprintf("%s-%d", base, estate.Id))

	// Добавляю в объект
	estate.Slug = result
}

func (s *ParseResidentEstate) createTitle(
	ctx context.Context,
	estate *domain.ResidentEstatePrepare,
	location locationDomain.ReversLocationRaw,
	translatedCities map[utils.TranslateMapKey]string) error {

	// Словари переводов
	translatedCategories := make(map[utils.TranslateMapKey]string)

	// Получаем переводы категорий
	tCategories, err := s.categoryService.GetAllTranslations(ctx, estate.CategoryID)
	if err != nil {
		s.logger.Error("Error in building Title - category translations", zap.Error(err))
		return err
	}

	for _, v := range *tCategories {
		translatedCategories[utils.TranslateMapKey{
			ID:       estate.CategoryID,
			Language: v.Language,
		}] = v.Name

	}
	if location.CityID == nil {
		s.logger.Error("CityID is nil", zap.Any("location", location))
		return err
	}

	// Шаблоны
	var templates = map[string]string{
		"en":    "For rent: %s in %s, %v € per month",
		"en-GB": "To rent: %s in %s, £%v per month",
		"ru":    "%s в аренду: %s %v € в месяц",
		"uk":    "%s в оренду: %s %v € на місяць",
		"es":    "Alquiler: %s en %s, %v € al mes",
		"pt-PT": "Para alugar: %s em %s, %v € por mês",
		"de":    "Zu vermieten: %s in %s, %v € pro Monat",
		"fr":    "À louer : %s à %s, %v € par mois",
		"it":    "In affitto: %s a %s, %v € al mese",
	}

	// Генерация title'ов
	for _, lang := range config.Languages {
		categoryKey := utils.TranslateMapKey{ID: estate.CategoryID, Language: lang}
		cityKey := utils.TranslateMapKey{ID: estate.CityID, Language: lang}

		catName, ok := translatedCategories[categoryKey]
		if !ok {
			s.logger.Warn("Missing category translation", zap.Any("key", categoryKey))
			catName = "Unknown category"
		}

		cityName, ok := translatedCities[cityKey]
		if !ok {
			// s.logger.Warn("Missing city translation", zap.Any("key", cityKey))
			if location.City != nil {
				cityName = *location.City
			} else {
				s.logger.Warn("location.City is nil")
				cityName = "Unknown city"
			}
		}

		tpl, ok := templates[lang]
		if !ok {
			tpl = templates["en"]
		}

		name := fmt.Sprintf(tpl, catName, cityName, estate.Price)

		estate.Title = append(estate.Title, domain.SeoField{
			Language: lang,
			Name:     name,
		})
	}
	s.logger.Debug("finish create Title")
	return nil
}

func (s *ParseResidentEstate) SaveBatch(ctx context.Context, objects []domain.ResidentEstatePrepare) error {
	return s.residentEstateRepo.SaveBatch(ctx, objects)
}
