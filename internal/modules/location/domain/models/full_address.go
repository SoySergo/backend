package locationModels

import (
	"github.com/SoySergo/backend/internal/translator"
	"github.com/paulmach/orb/geojson"
)

type AddressField struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type FullAddressObject struct {
	CountryID      translator.TranslationField `json:"country_id"`
	RegionID       translator.TranslationField `json:"region_id"`
	ProvinceID     translator.TranslationField `json:"province_id"`
	CityID         translator.TranslationField `json:"city_id"`
	DistrictID     *int                        `json:"district_id,omitempty"`
	NeighborhoodID *int                        `json:"neighborhood_id,omitempty"`
	Street         string                      `json:"street,omitempty"`
	House          string                      `json:"house,omitempty"`
	IsHouseVisible bool                        `json:"is_house_visible"`
	Transport      any                         `json:"transport"`
}

type ShortLocation struct {
	Province       translator.TranslationField `json:"province"`
	City           translator.TranslationField `json:"city"`
	District       *AddressField               `json:"district,omitempty"`
	Neighborhood   *AddressField               `json:"neighborhood,omitempty"`
	Street         string                      `json:"street,omitempty"`
	House          string                      `json:"house,omitempty"`
	IsHouseVisible bool                        `json:"is_house_visible"`
	Transport      any                         `json:"transport"`
	Coordinates    geojson.Geometry            `json:"coordinates"`
}

type ShortLocationFullTranslated struct {
	OutputShortAdmins
	Street         string           `json:"street,omitempty"`
	House          string           `json:"house,omitempty"`
	IsHouseVisible bool             `json:"is_house_visible"`
	Transport      any              `json:"transport"`
	Coordinates    geojson.Geometry `json:"coordinates"`
}

type InputShortAdmins struct {
	ProvinceID   int  `json:"province_id"`
	CityID       int  `json:"city_id"`
	District     *int `json:"district_id,omitempty"`
	Neighborhood *int `json:"neighborhood_id,omitempty"`
}

type OutputShortAdmins struct {
	Province     []translator.TranslationField `json:"province"`
	City         []translator.TranslationField `json:"city"`
	District     *AddressField                 `json:"district,omitempty"`
	Neighborhood *AddressField                 `json:"neighborhood,omitempty"`
}
