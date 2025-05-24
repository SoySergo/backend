package handler

import "github.com/paulmach/orb/geojson"

type AddressInput struct {
	Street         string        `json:"street"`
	House          string        `json:"house"`
	IsHouseVisible bool          `json:"is_house_visible"`
	Coordinates    geojson.Point `json:"coordinates" validate:"required"`
}
