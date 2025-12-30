package filterDTO

import (
	"fmt"

	"github.com/SoySergo/backend/internal/errors"
	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
	"github.com/SoySergo/backend/internal/utils"
)

type ResidentEstateFilterQuery struct {
	CountryIDs      []int   `query:"country_ids"`
	RegionIDs       []int   `query:"region_ids"`
	ProvinceIDs     []int   `query:"province_ids"`
	CityIDs         []int   `query:"city_ids"`
	DistrictIDs     []int   `query:"district_ids"`
	NeighborhoodIDs []int   `query:"neighborhood_ids"`
	CategoryIDs     []int   `query:"category_ids"`
	MinPrice        *int    `query:"min_price"`
	MaxPrice        *int    `query:"max_price"`
	Rooms           []int   `query:"rooms"`
	MinArea         *int    `query:"min_area"`
	MaxArea         *int    `query:"max_area"`
	Lang            string  `query:"lang"`
	MarkerType      string  `query:"marker_type"` // view, no_view, like, dislike
	GeometryIDs     []int64 `query:"geo_ids"`
	RawGeometryIDs  []int64 `query:"rgeo_ids"`
	Sort            string  `query:"sort"`
	SortOrder       string  `query:"sort_order"`
	Page            *int    `query:"page"`
}

func (q *ResidentEstateFilterQuery) Validate() *errors.AppError {
	var fieldErrors []errors.FieldError

	validMarkerTypes := map[string]bool{
		"no_view": true, "view": true, "like": true, "dislike": true,
	}
	if q.MarkerType != "" && !validMarkerTypes[q.MarkerType] {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field: "marker_type", Tag: "oneof=no_view view like dislike",
		})
	}

	if q.Lang != "" {
		q.Lang = utils.NormalizeAndValidateLanguage(q.Lang)
		// if err := utils.ValidateLanguage(q.Lang); err != nil {
		// 	if details, ok := err.Details.([]errors.FieldError); ok {
		// 		fieldErrors = append(fieldErrors, details...)
		// 	}
		// }
	}

	if q.MinPrice != nil && *q.MinPrice < 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{Field: "min_price", Tag: "min=0"})
	}
	if q.MaxPrice != nil && *q.MaxPrice < 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{Field: "max_price", Tag: "min=0"})
	}
	if q.MinPrice != nil && q.MaxPrice != nil && *q.MinPrice > *q.MaxPrice {
		fieldErrors = append(fieldErrors, errors.FieldError{Field: "min_price", Tag: "ltefield=max_price"})
	}

	if q.MinArea != nil && *q.MinArea < 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{Field: "min_area", Tag: "min=0"})
	}
	if q.MaxArea != nil && *q.MaxArea < 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{Field: "max_area", Tag: "min=0"})
	}
	if q.MinArea != nil && q.MaxArea != nil && *q.MinArea > *q.MaxArea {
		fieldErrors = append(fieldErrors, errors.FieldError{Field: "min_area", Tag: "ltefield=max_area"})
	}

	for _, gid := range q.GeometryIDs {
		if gid <= 0 {
			fieldErrors = append(fieldErrors, errors.FieldError{Field: "geometry_ids", Tag: "gt=0"})
			break
		}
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

func (q *ResidentEstateFilterQuery) ToFoolResidentEs(geometry []filterDomain.FilterGeometry) filterDomain.ResidentEstateFiltersFool {
	reFilter := filterDomain.ResidentEstateFilter{
		Sort:            q.Sort,
		SortOrder:       q.SortOrder,
		CountryIDs:      q.CountryIDs,
		RegionIDs:       q.RegionIDs,
		ProvinceIDs:     q.ProvinceIDs,
		CityIDs:         q.CityIDs,
		DistrictIDs:     q.DistrictIDs,
		NeighborhoodIDs: q.NeighborhoodIDs,
		CategoryIDs:     q.CategoryIDs,
		MinPrice:        q.MinPrice,
		MaxPrice:        q.MaxPrice,
		Rooms:           q.Rooms,
		MinArea:         q.MinArea,
		MaxArea:         q.MaxArea,
		Lang:            q.Lang,
		MarkerType:      q.MarkerType,
	}

	return filterDomain.ResidentEstateFiltersFool{
		ResidentEstateFilter: reFilter,
		Geometry:             geometry,
	}
}

// Преобразование в domain.Filter + []FilterGeometry
func (q *ResidentEstateFilterQuery) ToDomainFilter() (filterDomain.ResidentEstateFilter, []filterDomain.FilterGeometry) {
	geometries := make([]filterDomain.FilterGeometry, 0, len(q.GeometryIDs))
	for _, gid := range q.GeometryIDs {
		geometries = append(geometries, filterDomain.FilterGeometry{ID: int64(gid)})
	}

	return filterDomain.ResidentEstateFilter{
		Sort:            q.Sort,
		SortOrder:       q.SortOrder,
		CountryIDs:      q.CountryIDs,
		RegionIDs:       q.RegionIDs,
		ProvinceIDs:     q.ProvinceIDs,
		CityIDs:         q.CityIDs,
		DistrictIDs:     q.DistrictIDs,
		NeighborhoodIDs: q.NeighborhoodIDs,
		CategoryIDs:     q.CategoryIDs,
		MinPrice:        q.MinPrice,
		MaxPrice:        q.MaxPrice,
		Rooms:           q.Rooms,
		MinArea:         q.MinArea,
		MaxArea:         q.MaxArea,
		Lang:            q.Lang,
		MarkerType:      q.MarkerType,
	}, geometries
}
