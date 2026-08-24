package dump

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-116/internal/model"
)

type Kicker interface {
	Fire(model.ID) error
	Query(model.ID) (bool, error)
}

type MemoryKicker struct {
	mu       sync.Mutex
	fired    map[model.ID]int
	complete map[model.ID]bool
}

func NewMemoryKicker() *MemoryKicker {
	return &MemoryKicker{fired: map[model.ID]int{}, complete: map[model.ID]bool{}}
}

func (k *MemoryKicker) Fire(command model.ID) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.fired[command]++
	return nil
}

func (k *MemoryKicker) Query(command model.ID) (bool, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	_, known := k.fired[command]
	if !known {
		return false, errors.New("kicker command not found")
	}
	return k.complete[command], nil
}

func (k *MemoryKicker) Complete(command model.ID) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.complete[command] = true
}

func (k *MemoryKicker) FireCount(command model.ID) int {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.fired[command]
}
