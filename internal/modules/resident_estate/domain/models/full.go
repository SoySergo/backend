package residentEstateModels

import (
	"encoding/json"
	"time"

	categoryDomain "github.com/SoySergo/backend/internal/modules/category/domain"
	location "github.com/SoySergo/backend/internal/modules/location/domain/models"
)

type ResidentEstateFull struct {
	ID             int                        `json:"id"`
	OwnerID        *int                       `json:"owner_id,omitempty"`
	Category       *EstateCategory            `json:"category"`
	HouseType      *categoryDomain.HouseType  `json:"house_type,omitempty"`
	Location       string                     `json:"location"`
	Transport      json.RawMessage            `json:"transport,omitempty"`
	Address        location.FullAddressObject `json:"address"`
	Title          map[string]string          `json:"title"`
	Description    map[string]string          `json:"description"`
	Price          int                        `json:"price"`
	Area           int                        `json:"area"`
	Rooms          int                        `json:"rooms"`
	Floor          int                        `json:"floor"`
	Floors         *int                       `json:"floors,omitempty"`
	IsHouseVisible bool                       `json:"is_house_visible"`
	Link           string                     `json:"link"`
	DateCreate     time.Time                  `json:"date_create"`
	DateUpdate     *time.Time                 `json:"date_update,omitempty"`
	SEO            []SEOEstate                `json:"seo,omitempty"`
}
