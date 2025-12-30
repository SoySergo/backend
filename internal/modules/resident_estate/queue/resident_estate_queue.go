package residentEstateQueue

import (
	"sync"

	autoSearchDomain "github.com/SoySergo/backend/internal/modules/autosearch/domain"
)

type PropertyMatchQueue struct {
	mu            sync.Mutex
	savedBuffer   []autoSearchDomain.PropertyMatchCriteria
	updatedBuffer []autoSearchDomain.UpdatedPropertyMatchCriteria
}

func NewPropertyMatchQueue() *PropertyMatchQueue {
	return &PropertyMatchQueue{
		savedBuffer:   make([]autoSearchDomain.PropertyMatchCriteria, 0),
		updatedBuffer: make([]autoSearchDomain.UpdatedPropertyMatchCriteria, 0),
	}
}

// Add добавляет элемент в очередь сохранения
func (q *PropertyMatchQueue) AddInProcessBuffer(item autoSearchDomain.PropertyMatchCriteria) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.savedBuffer = append(q.savedBuffer, item)
}

// Add добавляет элемент в очередь сохранения
func (q *PropertyMatchQueue) AddInUpdateBuffer(item autoSearchDomain.UpdatedPropertyMatchCriteria) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.updatedBuffer = append(q.updatedBuffer, item)
}

// TakeAll извлекает и очищает очередь (для обработки)
func (q *PropertyMatchQueue) TakeAll() ([]autoSearchDomain.PropertyMatchCriteria, []autoSearchDomain.UpdatedPropertyMatchCriteria) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.savedBuffer) == 0 && len(q.updatedBuffer) == 0 {
		return nil, nil
	}

	resultS := make([]autoSearchDomain.PropertyMatchCriteria, len(q.savedBuffer))
	copy(resultS, q.savedBuffer)
	q.savedBuffer = q.savedBuffer[:0]

	resultU := make([]autoSearchDomain.UpdatedPropertyMatchCriteria, len(q.updatedBuffer))
	copy(resultU, q.updatedBuffer)
	q.updatedBuffer = q.updatedBuffer[:0]

	return resultS, resultU
}

// Len возвращает текущую длину очереди (необязательно, но может быть полезно)
func (q *PropertyMatchQueue) Len() (int, int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.savedBuffer), len(q.updatedBuffer)
}
