package filterDomain

import (
	"time"

	"github.com/paulmach/orb/geojson"
)

type FilterGeometry struct {
	ID       int64            `json:"id,omitempty"`
	Geometry geojson.Geometry `json:"geometry,omitempty"`
	FilterID int64            `json:"filter_id,omitempty"`
	LastUsed *time.Time       `json:"last_used,omitempty"`
}

type UpdateFilterGeometry struct {
	ID       *int64            `json:"id,omitempty"`
	Geometry *geojson.Geometry `json:"geometry,omitempty"`
	FilterID *int64            `json:"filter_id,omitempty"`
	LastUsed *time.Time        `json:"last_used,omitempty"`
}
