package queue

import (
	rEstate "github.com/SoySergo/backend/internal/modules/resident_estate/domain"
	rEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
)

type Queues struct {
	SaveResidentQueue chan rEstate.ResidentEstatePrepare
	NotifyQueue       chan rEstateModels.ResidentEstateShort
}

func NewQueues() *Queues {
	return &Queues{
		SaveResidentQueue: make(chan rEstate.ResidentEstatePrepare, 1000),
		NotifyQueue:       make(chan rEstateModels.ResidentEstateShort, 1000),
	}
}
