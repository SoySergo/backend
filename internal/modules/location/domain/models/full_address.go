package models

import "github.com/SoySergo/backend/internal/translator"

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
