package filterDomain

import (
	"fmt"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/utils"
)

type ResidentEstateFiltersFool struct {
	ResidentEstateFilter
	Geometry []FilterGeometry `json:"geometries,omitempty"`
}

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
	Rooms           []int     `json:"rooms,omitempty"`
	MinArea         *int      `json:"min_area,omitempty"`
	MaxArea         *int      `json:"max_area,omitempty"`
	Lang            string    `json:"lang,omitempty"`
	MarkerType      string    `json:"marker_type,omitempty"` // marker_from_filter_type_enum
	LastUsed        time.Time `json:"last_used,omitempty"`
	DateCreate      time.Time `json:"date_create,omitempty"`
}

func (f *ResidentEstateFilter) ValidateFilter() *errors.AppError {
	var fieldErrors []errors.FieldError

	// Проверка user_id
	if f.UserID == 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field: "user_id",
			Tag:   "required",
		})
	}

	// Проверка маркера
	validMarkerTypes := map[string]bool{
		"no_view": true,
		"view":    true,
		"like":    true,
		"dislike": true,
		"all":     true,
	}
	if f.MarkerType != "" && !validMarkerTypes[f.MarkerType] {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field: "marker_type",
			Tag:   "oneof=no_view view like dislike all",
		})
	}

	// Проверка языка (если есть в фильтре)
	if f.Lang != "" {
		if err := utils.ValidateLanguage(f.Lang); err != nil {
			// Извлекаем FieldError из Details
			if details, ok := err.Details.([]errors.FieldError); ok {
				fieldErrors = append(fieldErrors, details...)
			}
		}
	}

	// Диапазон цены
	if f.MinPrice != nil && f.MaxPrice != nil && *f.MinPrice > *f.MaxPrice {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field: "min_price",
			Tag:   "ltefield=max_price",
		})
	}

	// Дополнительная проверка для отрицательных значений цены
	if f.MinPrice != nil && *f.MinPrice < 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field: "min_price",
			Tag:   "min=0",
		})
	}
	if f.MaxPrice != nil && *f.MaxPrice < 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field: "max_price",
			Tag:   "min=0",
		})
	}

	// Диапазон плозади
	if f.MinArea != nil && f.MaxArea != nil && *f.MinArea > *f.MaxArea {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field: "min_area",
			Tag:   "ltefield=max_area",
		})
	}

	// Дополнительная проверка для отрицательных значений комнат
	if f.MinArea != nil && *f.MinArea < 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field: "min_area",
			Tag:   "min=0",
		})
	}
	if f.MaxArea != nil && *f.MaxArea < 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field: "max_area",
			Tag:   "min=0",
		})
	}

	if len(fieldErrors) > 0 {
		appErr := errors.NewValidationError(
			fmt.Errorf("validation failed for %d fields", len(fieldErrors)),
			"Filter validation failed",
		)
		appErr.Details = fieldErrors
		return appErr
	}

	return nil
}

func (f *ResidentEstateFilter) IsEmptyUpdate() bool {
	return f.Sort == "" &&
		f.SortOrder == "" &&
		len(f.CountryIDs) == 0 &&
		len(f.RegionIDs) == 0 &&
		len(f.ProvinceIDs) == 0 &&
		len(f.CityIDs) == 0 &&
		len(f.DistrictIDs) == 0 &&
		len(f.NeighborhoodIDs) == 0 &&
		len(f.CategoryIDs) == 0 &&
		f.MinPrice == nil &&
		f.MaxPrice == nil &&
		len(f.Rooms) == 0 &&
		f.MinArea == nil &&
		f.MaxArea == nil &&
		f.Lang == "" &&
		f.MarkerType == ""
}
