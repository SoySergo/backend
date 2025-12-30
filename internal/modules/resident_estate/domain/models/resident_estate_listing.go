package residentEstateModels

import (
	"time"

	attributesModels "github.com/SoySergo/backend/internal/modules/attributes/domain/models"
	categoryDomain "github.com/SoySergo/backend/internal/modules/category/domain"
	locationModels "github.com/SoySergo/backend/internal/modules/location/domain/models"
	mediaDomain "github.com/SoySergo/backend/internal/modules/media/domain"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
)

type ResidentEstateListing struct {
	ID        uint64                                `json:"id"`
	Owner     userDomain.OwnerShortInfo             `json:"owner"`
	Category  categoryDomain.CategoryTranslation    `json:"category"`
	HouseType *categoryDomain.TranslateHouseType    `json:"house_type,omitempty"`
	Location  locationModels.ShortLocation          `json:"location"`
	Title     attributesModels.AttributeTranslation `json:"title"`
	Price     int                                   `json:"price"`
	Area      int                                   `json:"area"`
	Rooms     int                                   `json:"rooms"`
	Floor     int                                   `json:"floor"`
	Floors    *int                                  `json:"floors,omitempty"`
	// IsHouseVisible bool                                  `json:"is_house_visible"`
	PreviewMedia *string              `json:"preview_media"`
	DateCreate   time.Time            `json:"date_create"`
	DateUpdate   *time.Time           `json:"date_update,omitempty"`
	Media        mediaDomain.AllMedia `json:"media"`
}

type ListingDetails struct {
	Count      int `json:"count"`
	Page       int `json:"page"`
	TotalPages int `json:"total_pages"`
}

type ListingResponse struct {
	ListingDetails
	Data []ResidentEstateListing `json:"data"`
}
