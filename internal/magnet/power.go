package magnet

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-116/internal/model"
)

type PowerSupply interface {
	SetCurrent(command model.ID, name string, amps float64) error
	ReadCurrent(name string) (float64, error)
}

type MemoryPower struct {
	mu       sync.Mutex
	currents map[string]float64
	commands []model.ID
}

func NewMemoryPower(initial map[string]float64) *MemoryPower {
	values := map[string]float64{}
	for key, value := range initial {
		values[key] = value
	}
	return &MemoryPower{currents: values}
}

func (p *MemoryPower) SetCurrent(command model.ID, name string, amps float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.currents[name] = amps
	p.commands = append(p.commands, command)
	return nil
}

func (p *MemoryPower) ReadCurrent(name string) (float64, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	value, ok := p.currents[name]
	if !ok {
		return 0, errors.New("unknown magnet")
	}
	return value, nil
}

func (p *MemoryPower) CommandCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.commands)
}
