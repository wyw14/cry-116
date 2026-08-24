package injector

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-116/internal/model"
)

type Device interface {
	Arm(model.ID, int64) error
	Fire(model.ID) error
	Disarm(model.ID) error
}

type MemoryDevice struct {
	mu    sync.Mutex
	armed map[model.ID]int64
	fired map[model.ID]bool
}

func NewMemoryDevice() *MemoryDevice {
	return &MemoryDevice{armed: map[model.ID]int64{}, fired: map[model.ID]bool{}}
}

func (d *MemoryDevice) Arm(command model.ID, epoch int64) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if command == "" || epoch <= 0 {
		return errors.New("invalid injector arm command")
	}
	d.armed[command] = epoch
	return nil
}

func (d *MemoryDevice) Fire(command model.ID) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.armed[command]; !ok {
		return errors.New("injector is not armed")
	}
	d.fired[command] = true
	return nil
}

func (d *MemoryDevice) Disarm(command model.ID) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.armed, command)
	return nil
}
