package residentEstateService

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/SoySergo/backend/config"
	locationDomain "github.com/SoySergo/backend/internal/modules/location/domain"
	residentEstateDomain "github.com/SoySergo/backend/internal/modules/resident_estate/domain"
	estateUtils "github.com/SoySergo/backend/internal/modules/resident_estate/utils"
	"github.com/SoySergo/backend/internal/utils"
)

func (s *ResidentEstateServ) generateSeoTitles(
	location locationDomain.ReversLocationRaw,
	cities map[utils.TranslateMapKey]string,
	categoryID int) map[string]string {
	// var titles []residentEstateDomain.SeoField
	r := rand.New(rand.NewSource(time.Now().UnixNano())) // локальный генератор

	result := make(map[string]string)

	for _, lang := range config.Languages {

		city, ok := cities[utils.TranslateMapKey{ID: *location.CityID, Language: lang}]
		if !ok {
			if location.City != nil {
				city = *location.City
			} else if location.Province != nil {
				city = *location.Province
			} else if location.Region != nil {
				city = *location.Region
			} else if location.Country != nil {
				city = *location.Country
			}
		}

		templates := estateUtils.SeoTitleTemplates[categoryID][lang]

		selected := templates[r.Intn(len(templates))]
		title := fmt.Sprintf(selected, city)

		// titles = append(titles, residentEstateDomain.SeoField{
		// 	Language: lang,
		// 	Name:     title,
		// })

		result[lang] = title
	}

	return result
}

// Переводы городов, атрибуты,
func (s *ResidentEstateServ) generateSeoDescription(
	location locationDomain.ReversLocationRaw,
	cities map[utils.TranslateMapKey]string,
	tAttrs map[utils.TranslateMapKey]string,
	estate residentEstateDomain.ResidentEstatePrepare) map[string]string {

	// var descriptions []residentEstateDomain.SeoField
	result := make(map[string]string)

	for _, lang := range config.Languages {
		cityName := cities[utils.TranslateMapKey{ID: estate.CityID, Language: lang}]
		if cityName == "" {
			cityName = *location.City
		}

		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		templates := estateUtils.SeoDescriptionTemplates[estate.CategoryID][lang]

		// Сбор параметров
		area := estate.Area
		rooms := estate.Rooms
		floor := estate.Floor

		// Характеристики — перевод через словарь
		var details []string

		for _, aValue := range estate.AttributeIDS {
			attrName := tAttrs[utils.TranslateMapKey{ID: aValue, Language: lang}]

			if attrName == "" || len(details) > 6 {
				continue
			}

			details = append(details, attrName)
		}

		if len(details) == 0 {
			details = append(details, "все удобства")
		}
		detailStr := strings.Join(details, ", ")

		// Шаблон и подстановка
		tmpl := templates[r.Intn(len(templates))]
		var desc string
		switch estate.CategoryID {
		case 1:
			desc = fmt.Sprintf(tmpl, cityName, area, rooms, floor, detailStr)
		case 2:
			desc = fmt.Sprintf(tmpl, cityName, area, rooms, detailStr)
		case 3:
			desc = fmt.Sprintf(tmpl, cityName, floor, detailStr)
		default:
			desc = fmt.Sprintf(tmpl, cityName, area, rooms, floor, detailStr)
		}

		result[lang] = desc

		// descriptions = append(descriptions, residentEstateDomain.SeoField{
		// 	Language: lang,
		// 	Name:     description,
		// })
	}
	return result
}
