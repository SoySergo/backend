package residentEstateDomain

import (
	"encoding/json"
	"time"

	mediaDomain "github.com/SoySergo/backend/internal/modules/media/domain"
	"github.com/paulmach/orb/geojson"
)

type SeoField struct {
	Language string `json:"language"`
	Name     string `json:"name"`
}

type ResidentEstatePrepare struct {
	Id             uint64
	OwnerID        int
	CategoryID     int
	CountryID      int
	RegionID       int
	ProvinceID     int
	CityID         int
	DistrictID     int
	NeighborhoodID int
	Street         *string
	House          *string
	IsHouseVisible bool
	Transport      json.RawMessage // временно
	Location       geojson.Point
	Slug           string
	Title          map[string]string

	Description  string
	Price        int
	Area         int
	Rooms        int
	Floor        int
	Floors       *int
	HouseTypeId  int
	Link         string
	DateCreate   time.Time
	DateUpdate   *time.Time
	AttributeIDS []int
	Media        []mediaDomain.Media
	// SeoTitles       []SeoField
	// SeoDescriptions []SeoField
	SeoTitles       map[string]string
	SeoDescriptions map[string]string
	PreviewMedia    string
}

// Создать текущее время в UTC
func (r *ResidentEstatePrepare) CreateDate() {
	now := time.Now().UTC()
	r.DateCreate = now
}

type ChangedField struct {
	Field string
	Value string
}

type ChangedFields struct {
	Old ChangedField
	New ChangedField
}
