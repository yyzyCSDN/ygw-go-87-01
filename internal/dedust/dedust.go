package dedust

import (
	"sync"

	"kilnoffgas/internal/model"
)

type Dedust struct {
	mu         sync.Mutex
	state      model.UnitState
	efficiency float64
	cycles     int
	backpressure float64
}

func NewDedust() *Dedust {
	return &Dedust{
		state:      model.UnitStandby,
		efficiency: 0.995,
	}
}

func (d *Dedust) State() model.UnitState {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.state
}

func (d *Dedust) SetState(state model.UnitState) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if state.Valid() {
		d.state = state
	}
}

func (d *Dedust) Handle(inlet float64) float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.state == model.UnitFault {
		return inlet
	}
	d.cycles++
	d.backpressure = inlet * 0.02
	outlet := inlet * (1 - d.efficiency)
	if outlet < 0 {
		outlet = 0
	}
	return outlet
}

func (d *Dedust) Efficiency() float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.efficiency
}

func (d *Dedust) Cycles() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.cycles
}

func (d *Dedust) Backpressure() float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.backpressure
}
