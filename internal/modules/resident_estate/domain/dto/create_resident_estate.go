package residentEstateDto

import (
	locationhandler "github.com/SoySergo/backend/internal/modules/location/domain/handler"
	media "github.com/SoySergo/backend/internal/modules/media/domain"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
)

type ResidentEstateInputFromParse struct {
	Owner           userDomain.Owner             `json:"owner" validate:"required"`
	Address         locationhandler.AddressInput `json:"address" validate:"required"`
	CategoryID      int                          `json:"category_id" validate:"required"`
	Price           int                          `json:"price" validate:"required"`
	Area            int                          `json:"area" validate:"required"`
	Rooms           int                          `json:"rooms" validate:"required"`
	Floor           int                          `json:"floor"`
	Floors          *int                         `json:"floors"`
	Characteristics *[]string                    `json:"characteristics"`
	Amenities       *[]string                    `json:"amenities"`
	LookTenants     *[]string                    `json:"look_tenants"`
	Media           []media.Media                `json:"media" validate:"required"`
	HouseTypeId     int                          `json:"house_type_id" validate:"required"`
	Link            string                       `json:"link" validate:"required"`
	Description     string                       `json:"description" validate:"required"`
}
