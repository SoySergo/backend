package markerDomain

import (
	"fmt"
	"time"

	"github.com/SoySergo/backend/internal/errors"
)

// MarkerType представляет тип маркера
type MarkerType string

const (
	MarkerTypeView    MarkerType = "view"
	MarkerTypeNoView  MarkerType = "no_view"
	MarkerTypeLike    MarkerType = "like"
	MarkerTypeDislike MarkerType = "dislike"
	MarkerTypeAll     MarkerType = "all"
)

var validTypesCreate = map[MarkerType]bool{
	MarkerTypeView:    true,
	MarkerTypeLike:    true,
	MarkerTypeDislike: true,
}

// ValidateType проверяет, что тип допустим, иначе возвращает кастомную ошибку
func (m MarkerType) ValidateType() error {

	if m != "" && !validTypesCreate[m] {
		fieldError := errors.FieldError{
			Field: "marker_type",
			Tag:   "oneof=view like dislike",
		}

		appErr := errors.NewValidationError(
			fmt.Errorf("validation failed"),
			"Filter validation failed",
		)
		appErr.Details = fieldError
		return appErr
	}
	return nil
}

// Marker представляет маркер недвижимости
type Marker struct {
	ID               int        `json:"id" db:"id"`
	Type             MarkerType `json:"type" db:"type"`
	UserID           int        `json:"user_id" db:"user_id"`
	ResidentEstateID uint64     `json:"resident_estate_id" db:"resident_estate_id"`
	DateCreate       time.Time  `json:"date_create" db:"date_create"`
	DateUpdate       time.Time  `json:"date_update" db:"date_update"`
}

// MarkerOperation представляет операцию с маркером для воркера
type MarkerOperation struct {
	Type             string // "create", "update", "delete"
	UserID           int
	ResidentEstateID uint64
	MarkerType       MarkerType
	Timestamp        time.Time
}

// MarkerFilter представляет фильтр для получения маркеров
type MarkerFilter struct {
	UserID            *int
	UserIDs           []int
	ResidentEstateID  *uint64
	ResidentEstateIDs []uint64
	MarkerType        *MarkerType
}
