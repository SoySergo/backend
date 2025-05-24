package domain

import (
	"time"

	mediaDomain "github.com/SoySergo/backend/internal/modules/media/domain"
	"github.com/paulmach/orb/geojson"
)

type SeoField struct {
	Language string `json:"language"`
	Name     string `json:"name"`
}

type ResidentEstatePrepare struct {
	Id              uint64
	OwnerID         uint64
	CategoryID      int
	CountryID       int
	RegionID        int
	ProvinceID      int
	CityID          int
	DistrictID      int
	NeighborhoodID  int
	Street          *string
	House           *string
	IsHouseVisible  bool
	Transport       *any // временно
	Location        geojson.Point
	Slug            string
	Title           []SeoField
	Description     string
	Price           int
	Area            int
	Rooms           int
	Floor           int
	Floors          *int
	HouseTypeId     int
	Link            string
	DateCreate      time.Time
	DateUpdate      *time.Time
	AttributeIDS    []int
	Media           []mediaDomain.Media
	SeoTitles       []SeoField
	SeoDescriptions []SeoField
}

// Создать текущее время в UTC
func (r *ResidentEstatePrepare) CreateDate() {
	now := time.Now().UTC()
	r.DateCreate = now
}
