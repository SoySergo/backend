package idgen

import (
	"log"
	"math"
	"sync"
	"time"

	"github.com/sony/sonyflake"
)

var (
	sf      *sonyflake.Sonyflake
	sfMutex sync.Mutex
)

func InitSonyflake(machineID uint16) {
	sf = sonyflake.NewSonyflake(sonyflake.Settings{
		MachineID: func() (uint16, error) {
			return machineID, nil
		},
	})
	if sf == nil {
		log.Fatal("Failed to initialize Sonyflake")
	}
}

const maxInt64 = uint64(math.MaxInt64)

// GenerateID generates a safe uint64 ID with retry logic
func GenerateID() uint64 {
	for {
		sfMutex.Lock()
		id, err := sf.NextID()
		sfMutex.Unlock()

		if err != nil {
			// Временная ошибка — повторим через миллисекунду
			time.Sleep(1 * time.Millisecond)
			continue
		}

		if id > maxInt64 {
			// Очень маловероятно, но защитим себя
			time.Sleep(1 * time.Millisecond)
			continue
		}

		return id
	}
}
