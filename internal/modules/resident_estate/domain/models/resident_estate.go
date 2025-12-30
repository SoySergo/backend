package residentEstateModels

import (
	"encoding/json"
	"time"

	attributesModels "github.com/SoySergo/backend/internal/modules/attributes/domain/models"
	categoryDomain "github.com/SoySergo/backend/internal/modules/category/domain"
	locationModels "github.com/SoySergo/backend/internal/modules/location/domain/models"
	mediaDomain "github.com/SoySergo/backend/internal/modules/media/domain"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
)

type ResidentEstateBase struct {
	ID             *uint64           `json:"id,omitempty"`
	OwnerID        int               `json:"owner_id,omitempty"`
	CategoryID     int               `json:"category_id"`
	CountryID      int               `json:"country_id"`
	RegionID       int               `json:"region_id"`
	ProvinceID     int               `json:"province_id"`
	CityID         int               `json:"city_id"`
	DistrictID     *int              `json:"district_id,omitempty"`
	NeighborhoodID *int              `json:"neighborhood_id,omitempty"`
	Street         string            `json:"street,omitempty"`
	House          string            `json:"house,omitempty"`
	IsHouseVisible bool              `json:"is_house_visible"`
	Transport      json.RawMessage   `json:"transport,omitempty"` // raw jsonb
	Location       string            `json:"location"`            // WKT or GeoJSON
	Slug           string            `json:"slug"`
	Title          map[string]string `json:"title"` // translations map[lang]title
	Price          int               `json:"price"`
	Area           int               `json:"area"`
	Rooms          int               `json:"rooms"`
	Floor          int               `json:"floor"`
	Floors         *int              `json:"floors,omitempty"`
	HouseTypeID    *int              `json:"house_type_id,omitempty"`
	Link           string            `json:"link"`
	PreviewMedia   *string           `json:"preview_media"`
	DateCreate     time.Time         `json:"date_create"`
	DateUpdate     *time.Time        `json:"date_update"`
}

type ResidentEstateDetailsResponse struct {
	ID              uint64                                  `json:"id"`
	Owner           userDomain.OwnerShortInfo               `json:"owner"`
	Location        locationModels.ShortLocation            `json:"location"`
	Slug            string                                  `json:"slug"`
	Seo             SEOEstate                               `json:"seo"`
	Category        categoryDomain.CategoryTranslation      `json:"category"`
	Title           string                                  `json:"title"`
	Price           int                                     `json:"price"`
	Area            int                                     `json:"area"`
	Rooms           int                                     `json:"rooms"`
	Floor           int                                     `json:"floor"`
	Floors          *int                                    `json:"floors,omitempty"`
	HouseType       *categoryDomain.TranslateHouseType      `json:"house_type,omitempty"`
	Description     EstateDescriptionTranslate              `json:"description"`
	Characteristics []attributesModels.AttributeTranslation `json:"characteristics,omitempty"`
	Amenities       []attributesModels.AttributeTranslation `json:"amenities,omitempty"`
	LookTenants     []attributesModels.AttributeTranslation `json:"look_tenants,omitempty"`
	Media           mediaDomain.AllMedia                    `json:"media"`
	DateCreate      time.Time                               `json:"date_create"`
	DateUpdate      *time.Time                              `json:"date_update,omitempty"`
}

// хз нужно ли или по частям собираю
type ResidentEstateDetailsAllLang struct {
	ID              uint64                                     `json:"id"`
	Owner           userDomain.OwnerShortInfo                  `json:"owner"`
	Location        locationModels.ShortLocationFullTranslated `json:"location"`
	Slug            string                                     `json:"slug"`
	Seo             []SEOEstate                                `json:"seo"`
	Category        []categoryDomain.CategoryTranslation       `json:"category"`
	Title           []string                                   `json:"title"`
	Price           int                                        `json:"price"`
	Area            int                                        `json:"area"`
	Rooms           int                                        `json:"rooms"`
	Floor           int                                        `json:"floor"`
	Floors          *int                                       `json:"floors,omitempty"`
	HouseType       []categoryDomain.TranslateHouseType        `json:"house_type,omitempty"`
	Description     []EstateDescriptionTranslate               `json:"description"`
	Characteristics []attributesModels.AttributesTranslated    `json:"characteristics,omitempty"`
	Amenities       []attributesModels.AttributesTranslated    `json:"amenities,omitempty"`
	LookTenants     []attributesModels.AttributesTranslated    `json:"look_tenants,omitempty"`
	Media           mediaDomain.AllMedia                       `json:"media"`
	DateCreate      time.Time                                  `json:"date_create"`
	DateUpdate      *time.Time                                 `json:"date_update,omitempty"`
}

type ResidentEstateChange struct {
	ID             uint64             `json:"id,omitempty"`
	OwnerID        *int               `json:"owner_id,omitempty"`
	CategoryID     *int               `json:"category_id"`
	CountryID      *int               `json:"country_id"`
	RegionID       *int               `json:"region_id"`
	ProvinceID     *int               `json:"province_id"`
	CityID         *int               `json:"city_id"`
	DistrictID     *int               `json:"district_id,omitempty"`
	NeighborhoodID *int               `json:"neighborhood_id,omitempty"`
	Street         *string            `json:"street,omitempty"`
	House          *string            `json:"house,omitempty"`
	IsHouseVisible *bool              `json:"is_house_visible"`
	Transport      *json.RawMessage   `json:"transport,omitempty"` // raw jsonb
	Location       *string            `json:"location"`            // WKT or GeoJSON
	Slug           *string            `json:"slug"`
	Title          *map[string]string `json:"title"` // translations map[lang]title
	Price          *int               `json:"price"`
	Area           *int               `json:"area"`
	Rooms          *int               `json:"rooms"`
	Floor          *int               `json:"floor"`
	Floors         *int               `json:"floors,omitempty"`
	HouseTypeID    *int               `json:"house_type_id,omitempty"`
	PreviewMedia   *string            `json:"preview_media"`
	DateUpdate     *time.Time         `json:"date_update"`
}
