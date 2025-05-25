package filterDomainService

import "github.com/paulmach/orb/geojson"

type FilterGeometryService interface {
	Create(geometry *geojson.Geometry) (uint64, error)
	Delete(id uint64) error
	GetByID(id uint64) (*geojson.Geometry, error)
}
