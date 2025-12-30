package autoSearchDomain

import (
	"time"

	residentEstateDomain "github.com/SoySergo/backend/internal/modules/resident_estate/domain"
	"github.com/paulmach/orb/geojson"
)

// id SERIAL PRIMARY KEY,
//     settings_id INT REFERENCES auto_search_estate_settings(id) ON DELETE CASCADE NOT NULL,
//     filter_id INT REFERENCES resident_estate_filters(id) ON DELETE CASCADE NOT NULL,
//     estate_id INT REFERENCES resident_estate(id) ON DELETE CASCADE NOT NULL,
//     date_create TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL

type ProcessedData struct {
	Original  PropertyMatchCriteria
	Processed bool
	Timestamp time.Time
}

type AutoSearchObject struct {
	ID         uint64    `json:"id"`
	SettingsID int       `json:"settings_id"`
	FilterID   int64     `json:"filter_id"`
	ObjectID   uint64    `json:"object_id"`
	DateCreate time.Time `json:"date_create"`
}

// PropertyMatchCriteria представляет критерии для поиска подходящих пользователей
type PropertyMatchCriteria struct {
	ID             uint64        `json:"id"`
	CountryID      int           `json:"country_id,omitempty"`
	RegionID       int           `json:"region_id,omitempty"`
	ProvinceID     int           `json:"province_id,omitempty"`
	CityID         int           `json:"city_id,omitempty"`
	DistrictID     *int          `json:"district_id,omitempty"`
	NeighborhoodID *int          `json:"neighborhood_id,omitempty"`
	CategoryID     int           `json:"category_id,omitempty"`
	Price          int           `json:"price,omitempty"`
	Rooms          int           `json:"rooms,omitempty"`
	Area           int           `json:"area,omitempty"`
	Coordinates    geojson.Point `json:"coordinates,omitempty"` // для проверки геометрии
}

type UpdatedPropertyMatchCriteria struct {
	PropertyMatchCriteria PropertyMatchCriteria
	Fields                []residentEstateDomain.ChangedFields
}

type SaveToList struct {
	SettingsID int
	FilterID   int
	EstateID   uint64
	UserID     int
}
