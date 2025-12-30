package residentEstateQueueDomain

import residentEstateDomain "github.com/SoySergo/backend/internal/modules/resident_estate/domain"

type ResidentEstateQueue interface {
	Add(item residentEstateDomain.ResidentEstatePrepare)
}
