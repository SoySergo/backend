package residentEstateModels

import (
	"strconv"
	"time"

	attributesModels "github.com/SoySergo/backend/internal/modules/attributes/domain/models"
	categoryDomain "github.com/SoySergo/backend/internal/modules/category/domain"
	locationModels "github.com/SoySergo/backend/internal/modules/location/domain/models"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	"github.com/SoySergo/backend/internal/translator"
)

// type ResidentEstateShort struct {
// 	ID       int    `json:"id"`
// 	Slug     string `json:"slug"`
// 	Title    string `json:"title"` // локализованная версия
// 	Price    int    `json:"price"`
// 	Area     int    `json:"area"`
// 	Rooms    int    `json:"rooms"`
// 	Location string `json:"location"`
// 	ImageURL string `json:"image_url,omitempty"` // если есть
// }

type ResidentEstateShortFullTranslate struct {
	ID           uint64                                     `json:"id"`
	Owner        userDomain.OwnerShortInfo                  `json:"owner"`
	Category     []categoryDomain.CategoryTranslation       `json:"category"`
	HouseType    []categoryDomain.TranslateHouseType        `json:"house_type,omitempty"`
	Location     locationModels.ShortLocationFullTranslated `json:"location"`
	Title        []attributesModels.AttributeTranslation    `json:"title"`
	Price        int                                        `json:"price,omitempty"`
	Area         int                                        `json:"area,omitempty"`
	Rooms        int                                        `json:"rooms,omitempty"`
	Floor        int                                        `json:"floor"`
	Floors       *int                                       `json:"floors,omitempty"`
	PreviewMedia string                                     `json:"preview_media,omitempty"`
	DateCreate   time.Time                                  `json:"date_create"`
	DateUpdate   *time.Time                                 `json:"date_update,omitempty"`
}

type ResidentEstateShort struct {
	ID string `json:"id"` // Что бы фронтенд не округлял
	// ID           uint64                                `json:"id"`
	Owner        userDomain.OwnerShortInfo             `json:"owner"`
	Category     categoryDomain.CategoryTranslation    `json:"category"`
	HouseType    *categoryDomain.TranslateHouseType    `json:"house_type,omitempty"`
	Location     locationModels.ShortLocation          `json:"location"`
	Title        attributesModels.AttributeTranslation `json:"title"`
	Price        int                                   `json:"price,omitempty"`
	Area         int                                   `json:"area,omitempty"`
	Rooms        int                                   `json:"rooms,omitempty"`
	Floor        int                                   `json:"floor"`
	Floors       *int                                  `json:"floors,omitempty"`
	PreviewMedia string                                `json:"preview_media,omitempty"`
	DateCreate   time.Time                             `json:"date_create"`
	DateUpdate   *time.Time                            `json:"date_update,omitempty"`
}

func (r ResidentEstateShortFullTranslate) ToResidentEstateShort(lang string) ResidentEstateShort {
	return ResidentEstateShort{
		ID:           strconv.FormatUint(r.ID, 10), // Чтобы фронтенд не округлял автоматом
		Owner:        r.Owner,
		Category:     pickCategoryByLang(r.Category, lang),
		HouseType:    pickHouseTypeByLang(r.HouseType, lang),
		Location:     pickLocationByLang(r.Location, lang),
		Title:        pickAttributeByLang(r.Title, lang),
		Price:        r.Price,
		Area:         r.Area,
		Rooms:        r.Rooms,
		Floor:        r.Floor,
		Floors:       r.Floors,
		PreviewMedia: r.PreviewMedia,
		DateCreate:   r.DateCreate,
		DateUpdate:   r.DateUpdate,
	}
}

func pickCategoryByLang(categories []categoryDomain.CategoryTranslation, lang string) categoryDomain.CategoryTranslation {
	for _, c := range categories {
		if c.Language == lang {
			return c
		}
	}
	if len(categories) > 0 {
		return categories[0] // fallback
	}
	return categoryDomain.CategoryTranslation{}
}

func pickHouseTypeByLang(types []categoryDomain.TranslateHouseType, lang string) *categoryDomain.TranslateHouseType {
	for _, t := range types {
		if t.Language == lang {
			return &t
		}
	}
	if len(types) > 0 {
		return &types[0] // fallback
	}
	return nil
}

func pickAttributeByLang(attrs []attributesModels.AttributeTranslation, lang string) attributesModels.AttributeTranslation {
	for _, a := range attrs {
		if a.Language == lang {
			return a
		}
	}
	if len(attrs) > 0 {
		return attrs[0] // fallback
	}
	return attributesModels.AttributeTranslation{}
}

func pickLocationByLang(loc locationModels.ShortLocationFullTranslated, lang string) locationModels.ShortLocation {
	return locationModels.ShortLocation{
		Province:       pickTranslationField(loc.Province, lang),
		City:           pickTranslationField(loc.City, lang),
		District:       loc.District,
		Neighborhood:   loc.Neighborhood,
		Street:         loc.Street,
		House:          loc.House,
		IsHouseVisible: loc.IsHouseVisible,
		Transport:      loc.Transport,
		Coordinates:    loc.Coordinates,
	}
}

func pickTranslationField(translations []translator.TranslationField, lang string) translator.TranslationField {
	for _, t := range translations {
		if t.Language == lang {
			return t
		}
	}
	if len(translations) > 0 {
		return translations[0] // fallback
	}
	return translator.TranslationField{}
}
