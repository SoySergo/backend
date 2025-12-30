package residentEstateService

import (
	"github.com/SoySergo/backend/internal/modules/attributes"
	category "github.com/SoySergo/backend/internal/modules/category/service"
	filterDomainService "github.com/SoySergo/backend/internal/modules/filter/domain/service"
	location "github.com/SoySergo/backend/internal/modules/location/service"
	markerService "github.com/SoySergo/backend/internal/modules/markers/service"
	mediaDomainService "github.com/SoySergo/backend/internal/modules/media/domain/service"
	residentEstateQueueDomain "github.com/SoySergo/backend/internal/modules/resident_estate/domain/queue"
	residentEstateDomainRepository "github.com/SoySergo/backend/internal/modules/resident_estate/domain/repository"
	residentEstateDomainService "github.com/SoySergo/backend/internal/modules/resident_estate/domain/service"
	residentEstateQueue "github.com/SoySergo/backend/internal/modules/resident_estate/queue"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	"go.uber.org/zap"
)

type ResidentEstateServ struct {
	residentEstateRepo residentEstateDomainRepository.ResidentEstateRepository
	logger             *zap.Logger
	queue              residentEstateQueueDomain.ResidentEstateQueue
	queueMQ            *residentEstateQueue.PropertyMatchQueue
	ownerService       userDomain.OwnerService
	attrService        attributes.AttributesService
	locationService    location.LocationService
	categoryService    category.CategoryService
	mediaService       mediaDomainService.MediaService
	filterGeomService  filterDomainService.FilterGeometryService
	filterService      filterDomainService.FiltersResidentEstateService
	markerService      markerService.MarkerService
}

func NewResidentEstateService(
	logger *zap.Logger,
	queue residentEstateQueueDomain.ResidentEstateQueue,
	queueMQ *residentEstateQueue.PropertyMatchQueue,
	residentEstateRepo residentEstateDomainRepository.ResidentEstateRepository,
	ownerService userDomain.OwnerService,
	attrService attributes.AttributesService,
	locationService location.LocationService,
	categoryService category.CategoryService,
	mediaService mediaDomainService.MediaService,
	filterGeomService filterDomainService.FilterGeometryService,
	filterService filterDomainService.FiltersResidentEstateService,
	markerService markerService.MarkerService,
) residentEstateDomainService.ResidentEstateService {
	return &ResidentEstateServ{
		logger:             logger,
		queue:              queue,
		queueMQ:            queueMQ,
		residentEstateRepo: residentEstateRepo,
		ownerService:       ownerService,
		attrService:        attrService,
		locationService:    locationService,
		categoryService:    categoryService,
		mediaService:       mediaService,
		filterGeomService:  filterGeomService,
		filterService:      filterService,
		markerService:      markerService,
	}
}
