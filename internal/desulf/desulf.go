package desulf

import (
	"sync"

	"kilnoffgas/internal/model"
)

type Desulf struct {
	mu      sync.Mutex
	state   model.UnitState
	limit   float64
	dose    model.Dose
	history []model.Dose
}

func NewDesulf() *Desulf {
	return &Desulf{
		state: model.UnitStandby,
		limit: 0,
	}
}

func (d *Desulf) State() model.UnitState {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.state
}

func (d *Desulf) SetState(state model.UnitState) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if state.Valid() {
		d.state = state
	}
}

func (d *Desulf) Limit() float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.limit
}

func (d *Desulf) Dose() model.Dose {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dose
}

func (d *Desulf) DoseSeq() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dose.Seq
}

func (d *Desulf) ApplyLimit(limit float64) error {
	if limit < 0 {
		return model.ErrInvalidDose
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if limit == d.limit {
		return nil
	}
	d.limit = limit
	d.redispatchLocked(limit)
	return nil
}
func (d *Desulf) redispatchLocked(limit float64) {
	d.dose.Seq++
	d.dose.Limit = limit
	d.dose.Rate = doseRate(limit)
	d.history = append(d.history, d.dose)
	if len(d.history) > 16 {
		d.history = d.history[len(d.history)-16:]
	}
}

func (d *Desulf) DoseHistory() []model.Dose {
	d.mu.Lock()
	defer d.mu.Unlock()
	history := make([]model.Dose, len(d.history))
	copy(history, d.history)
	return history
}

func doseRate(limit float64) float64 {
	if limit <= 0 {
		return 0
	}
	return 0.42 * limit
}
