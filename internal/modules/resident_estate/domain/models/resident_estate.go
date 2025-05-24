package models

import "encoding/json"

type ResidentEstateBase struct {
	OwnerID        *int            `json:"owner_id,omitempty"`
	CategoryID     int             `json:"category_id"`
	CountryID      int             `json:"country_id"`
	RegionID       int             `json:"region_id"`
	ProvinceID     int             `json:"province_id"`
	CityID         int             `json:"city_id"`
	DistrictID     *int            `json:"district_id,omitempty"`
	NeighborhoodID *int            `json:"neighborhood_id,omitempty"`
	Street         string          `json:"street,omitempty"`
	House          string          `json:"house,omitempty"`
	IsHouseVisible bool            `json:"is_house_visible"`
	Transport      json.RawMessage `json:"transport,omitempty"` // raw jsonb
	Location       string          `json:"location"`            // WKT or GeoJSON
	Slug           string          `json:"slug"`
	Title          json.RawMessage `json:"title"` // translations map[lang]title
	Price          int             `json:"price"`
	Area           int             `json:"area"`
	Rooms          int             `json:"rooms"`
	Floor          int             `json:"floor"`
	Floors         *int            `json:"floors,omitempty"`
	HouseTypeID    *int            `json:"house_type_id,omitempty"`
	Link           string          `json:"link"`
}
