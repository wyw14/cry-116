package interlock

import (
	"sort"
	"sync"
	"time"
)

type Fact struct {
	Name     string    `json:"name"`
	Safe     bool      `json:"safe"`
	Detail   string    `json:"detail"`
	Revision int64     `json:"revision"`
	At       time.Time `json:"at"`
}

type Decision struct {
	Safe     bool     `json:"safe"`
	Revision int64    `json:"revision"`
	Reasons  []string `json:"reasons"`
	Facts    []Fact   `json:"facts"`
}

type Arbiter struct {
	mu       sync.Mutex
	facts    map[string]Fact
	revision int64
}

func NewArbiter() *Arbiter {
	return &Arbiter{facts: map[string]Fact{}}
}

func (a *Arbiter) Submit(fact Fact) Decision {
	a.mu.Lock()
	defer a.mu.Unlock()
	current, exists := a.facts[fact.Name]
	if !exists || fact.Revision >= current.Revision {
		a.facts[fact.Name] = fact
		a.revision++
	}
	return a.decide()
}

func (a *Arbiter) decide() Decision {
	decision := Decision{Safe: len(a.facts) > 0, Revision: a.revision}
	for _, fact := range a.facts {
		decision.Facts = append(decision.Facts, fact)
		if !fact.Safe {
			decision.Safe = false
			decision.Reasons = append(decision.Reasons, fact.Name+": "+fact.Detail)
		}
	}
	sort.Slice(decision.Facts, func(i, j int) bool { return decision.Facts[i].Name < decision.Facts[j].Name })
	sort.Strings(decision.Reasons)
	return decision
}

func (a *Arbiter) Decision() Decision {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.decide()
}
