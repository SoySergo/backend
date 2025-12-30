package residentEstateService

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/SoySergo/backend/config"
	attributesModels "github.com/SoySergo/backend/internal/modules/attributes/domain/models"
	autoSearchDomain "github.com/SoySergo/backend/internal/modules/autosearch/domain"
	locationDomain "github.com/SoySergo/backend/internal/modules/location/domain"
	residentEstateDomain "github.com/SoySergo/backend/internal/modules/resident_estate/domain"
	residentEstateDto "github.com/SoySergo/backend/internal/modules/resident_estate/domain/dto"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	"github.com/SoySergo/backend/pkg/idgen"

	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	"github.com/SoySergo/backend/internal/utils"
	"github.com/gosimple/slug"
	"github.com/paulmach/orb/geojson"
	"go.uber.org/zap"
)

func (s *ResidentEstateServ) ProcessData(
	ctx context.Context,
	data []residentEstateDto.ResidentEstateInputFromParse,
) {

	s.logger.Debug("Log in ProcessData")

	var owners []userDomain.OwnerEstateCreate
	var prepareEstates []residentEstateDomain.ResidentEstatePrepare

	//attributes Хранят в ключе тип и имя (characteristics name)
	// а в значении слайс айдишников объекта
	attributes := make(map[attributesModels.AttributeTypeName][]uint64)
	locationPoints := make(map[uint64]geojson.Point)

	for _, item := range data {
		// Создание ID объекта недвижимости
		id := idgen.GenerateID()

		owner := userDomain.OwnerEstateCreate{
			EstateID: id,
			Owner: userDomain.Owner{
				Name:        item.Owner.Name,
				IsOwner:     item.Owner.IsOwner,
				CompanyName: item.Owner.CompanyName,
				Phone:       item.Owner.Phone,
			},
		}
		owners = append(owners, owner)

		if item.Characteristics != nil {
			for _, v := range *item.Characteristics {
				attrKey := attributesModels.AttributeTypeName{Type: "charatacteristics", Name: v}
				attributes[attrKey] = append(attributes[attrKey], id)
			}
		}

		if item.Amenities != nil {
			for _, v := range *item.Amenities {
				attrKey := attributesModels.AttributeTypeName{Type: "amenities", Name: v}
				attributes[attrKey] = append(attributes[attrKey], id)
			}
		}

		if item.LookTenants != nil {
			for _, v := range *item.LookTenants {
				attrKey := attributesModels.AttributeTypeName{Type: "lookTenants", Name: v}
				attributes[attrKey] = append(attributes[attrKey], id)
			}
		}
		// Проверка наличия координат
		if len(item.Address.Coordinates) != 2 {
			s.logger.Warn("Missing or invalid coordinates for item", zap.Uint64("id", id))
			continue
		}

		locationPoints[id] = item.Address.Coordinates

		var prevMedia string
		for _, v := range item.Media {
			if v.Type == "photo" && v.Idx == 0 {
				prevMedia = v.WebUrl
				break
			}
		}

		// Создаем заготовку для объекта недвижимости
		estate := residentEstateDomain.ResidentEstatePrepare{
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
			Description:    item.Description,
			PreviewMedia:   prevMedia,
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
				zap.Int("OwnerID: ", ownerID),
			)
		} else {
			s.logger.Debug("Owner Not Found for Estate",
				zap.Uint64("EstateID: ", estateId),
				zap.Int("OwnerID: ", ownerID),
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

		coordStr, err := json.Marshal(prepareEstates[i].Location)
		if err != nil {
			s.logger.Error("Error marshaled coordinates", zap.Error(err))
		}

		// Сохранить в кэш
		s.SaveRawEstate(ctx, &residentEstateModels.ResidentEstateBase{
			ID:             &estateId,
			OwnerID:        prepareEstates[i].OwnerID,
			CategoryID:     prepareEstates[i].CategoryID,
			CountryID:      prepareEstates[i].CountryID,
			RegionID:       prepareEstates[i].RegionID,
			ProvinceID:     prepareEstates[i].ProvinceID,
			CityID:         prepareEstates[i].CityID,
			DistrictID:     &prepareEstates[i].DistrictID,
			NeighborhoodID: &prepareEstates[i].NeighborhoodID,
			Street:         *prepareEstates[i].Street,
			House:          *prepareEstates[i].House,
			IsHouseVisible: prepareEstates[i].IsHouseVisible,
			Transport:      prepareEstates[i].Transport,
			Location:       string(coordStr),
			Slug:           prepareEstates[i].Slug,
			Title:          prepareEstates[i].Title,
			Price:          prepareEstates[i].Price,
			Area:           prepareEstates[i].Area,
			Rooms:          prepareEstates[i].Rooms,
			Floor:          prepareEstates[i].Floor,
			Floors:         prepareEstates[i].Floors,
			HouseTypeID:    &prepareEstates[i].HouseTypeId,
			Link:           prepareEstates[i].Link,
			PreviewMedia:   &prepareEstates[i].PreviewMedia,
			DateCreate:     prepareEstates[i].DateCreate,
			DateUpdate:     prepareEstates[i].DateUpdate,
		})

		// В очередь на Подбор
		s.queueMQ.AddInProcessBuffer(autoSearchDomain.PropertyMatchCriteria{
			ID:             prepareEstates[i].Id,
			CountryID:      prepareEstates[i].CountryID,
			RegionID:       prepareEstates[i].RegionID,
			ProvinceID:     prepareEstates[i].ProvinceID,
			CityID:         prepareEstates[i].CityID,
			DistrictID:     &prepareEstates[i].DistrictID,
			NeighborhoodID: &prepareEstates[i].NeighborhoodID,
			CategoryID:     prepareEstates[i].CategoryID,
			Price:          prepareEstates[i].Price,
			Rooms:          prepareEstates[i].Rooms,
			Area:           prepareEstates[i].Area,
			Coordinates:    prepareEstates[i].Location,
		})

		// В очередь на сохранение
		s.queue.Add(prepareEstates[i])

	}

	// TODO: Build seo (batch)

	// TODO: Final update (create: date_time)

	// TODO: Save all to cache (background: collect objects,
	// every 10 minutes or > 50 elements -> save batch )

	// TODO: Test sender (logger)

}

func (s *ResidentEstateServ) createSlug(estate *residentEstateDomain.ResidentEstatePrepare, location locationDomain.ReversLocationRaw) {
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

func (s *ResidentEstateServ) createTitle(
	ctx context.Context,
	estate *residentEstateDomain.ResidentEstatePrepare,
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

	for lang, value := range tCategories {
		translatedCategories[utils.TranslateMapKey{
			ID:       estate.CategoryID,
			Language: lang,
		}] = value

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

	titleMap := make(map[string]string)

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

		titleMap[lang] = name

		// estate.Title = append(estate.Title, residentEstateDomain.SeoField{
		// 	Language: lang,
		// 	Name:     name,
		// })
	}
	estate.Title = titleMap
	s.logger.Debug("finish create Title")
	return nil
}

func (s *ResidentEstateServ) SaveBatch(ctx context.Context, objects []residentEstateDomain.ResidentEstatePrepare) error {
	return s.residentEstateRepo.SaveBatch(ctx, objects)
}
