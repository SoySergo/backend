package filterDomain

import "time"

type ResidentEstateFilter struct {
	ID              int64     `json:"id,omitempty"`
	UserID          int       `json:"user_id,omitempty"`
	Sort            string    `json:"sort,omitempty"`       // sort_enum
	SortOrder       string    `json:"sort_order,omitempty"` // order_enum
	CountryIDs      []int     `json:"country_ids,omitempty"`
	RegionIDs       []int     `json:"region_ids,omitempty"`
	ProvinceIDs     []int     `json:"province_ids,omitempty"`
	CityIDs         []int     `json:"city_ids,omitempty"`
	DistrictIDs     []int     `json:"district_ids,omitempty"`
	NeighborhoodIDs []int     `json:"neighborhood_ids,omitempty"`
	CategoryIDs     []int     `json:"category_ids,omitempty"`
	MinPrice        *int      `json:"min_price,omitempty"`
	MaxPrice        *int      `json:"max_price,omitempty"`
	MinRooms        *int      `json:"min_rooms,omitempty"`
	MaxRooms        *int      `json:"max_rooms,omitempty"`
	Lang            string    `json:"lang,omitempty"`
	MarkerType      string    `json:"marker_type,omitempty"` // marker_from_filter_type_enum
	LastUsed        time.Time `json:"last_used,omitempty"`
	DateCreate      time.Time `json:"date_create,omitempty"`
}
