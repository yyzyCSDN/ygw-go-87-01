package emission

import (
	"context"
	"sync"
	"time"

	"kilnoffgas/internal/model"
)

type WritebackFunc func(id string, state model.UnitState) error

type Monitor struct {
	mu         sync.Mutex
	units      map[string]*model.Unit
	readings   map[string][]model.Reading
	stableUnits map[string]bool
	limit      model.Limit
	bypassed   bool
	valveOpened bool
	valveStuck bool
	writeback  WritebackFunc
	boot       model.Snapshot
	flowStable func() bool
	recoveries int
	now        func() time.Time
}

func NewMonitor() *Monitor {
	m := &Monitor{
		units:    make(map[string]*model.Unit),
		readings: make(map[string][]model.Reading),
		stableUnits: make(map[string]bool),
		flowStable: func() bool { return true },
		now:      time.Now,
	}
	m.boot = m.snapshotLocked()
	return m
}

func (m *Monitor) Register(unit model.Unit) {
	m.mu.Lock()
	defer m.mu.Unlock()
	copy := unit
	copy.UpdatedAt = m.now().UTC()
	m.units[unit.ID] = &copy
}

func (m *Monitor) Unit(id string) *model.Unit {
	m.mu.Lock()
	defer m.mu.Unlock()
	unit, ok := m.units[id]
	if !ok {
		return nil
	}
	copy := *unit
	return &copy
}

func (m *Monitor) CheckUnit(id string) (float64, error) {
	if id == "" {
		return 0, model.ErrUnitNotFound
	}
	unit := m.Unit(id)
	if unit == nil {
		return 0, model.ErrUnitNotFound
	}
	if !unit.Kind.Valid() {
		return 0, model.ErrUnitNotFound
	}
	return unit.Emission, nil
}

func (m *Monitor) ApplyLimit(limit model.Limit) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.limit = limit
}

func (m *Monitor) Limit() model.Limit {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.limit
}

func (m *Monitor) SetValveStuck(value bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.valveStuck = value
}

func (m *Monitor) Bypass() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.valveStuck {
		// The bypass valve failed to actuate. Exhaust keeps venting
		// straight, so the bypass state must NOT be reported as active.
		m.valveOpened = false
		m.bypassed = false
		return model.ErrBypassFailed
	}
	m.valveOpened = true
	m.bypassed = true
	return nil
}

func (m *Monitor) Bypassed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.bypassed
}

func (m *Monitor) ValveOpened() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.valveOpened
}

func (m *Monitor) SafeUnit(id string) (model.Unit, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	unit, ok := m.units[id]
	if !ok || unit == nil {
		return model.Unit{}, false
	}
	return *unit, true
}

func (m *Monitor) SetWriteback(fn WritebackFunc) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writeback = fn
}

func (m *Monitor) SetFlowStable(fn func() bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.flowStable = fn
}

func (m *Monitor) Restore(id string) error {
	m.mu.Lock()
	unit, ok := m.units[id]
	if !ok {
		m.mu.Unlock()
		return model.ErrUnitNotFound
	}
	unit.State = model.UnitRecovered
	unit.Recovered = true
	unit.UpdatedAt = m.now().UTC()
	writeback := m.writeback
	m.mu.Unlock()
	if writeback == nil {
		return nil
	}
	for attempt := 0; attempt < 2; attempt++ {
		if err := writeback(id, model.UnitRecovered); err == nil {
			return nil
		}
	}
	return model.ErrWritebackFailed
}

func (m *Monitor) RecordReading(reading model.Reading) {
	m.mu.Lock()
	defer m.mu.Unlock()
	reading.At = m.now().UTC()
	m.readings[reading.UnitID] = append(m.readings[reading.UnitID], reading)
	if len(m.readings[reading.UnitID]) > 8 {
		m.readings[reading.UnitID] = m.readings[reading.UnitID][len(m.readings[reading.UnitID])-8:]
	}
	if unit, ok := m.units[reading.UnitID]; ok {
		unit.Emission = reading.Value
		unit.UpdatedAt = reading.At
	}
}

func (m *Monitor) WaitStable(ctx context.Context, id string, timeout time.Duration) error {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		if m.stable(id) {
			m.markStable(id)
			return nil
		}
		select {
		case <-ctx.Done():
			return model.ErrNotStable
		case <-deadline.C:
			return model.ErrStableTimeout
		case <-ticker.C:
		}
	}
}

func (m *Monitor) markStable(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stableUnits[id] = true
}

func (m *Monitor) Stable(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stableUnits[id]
}

func (m *Monitor) ResetStable(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.stableUnits, id)
}

func (m *Monitor) stable(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.flowStable() {
		return false
	}
	history := m.readings[id]
	if len(history) < 3 {
		return false
	}
	last := history[len(history)-3:]
	for index := 1; index < len(last); index++ {
		delta := last[index].Value - last[index-1].Value
		if delta < 0 {
			delta = -delta
		}
		if delta > 0.5 {
			return false
		}
	}
	return true
}

func (m *Monitor) Units() []model.Unit {
	m.mu.Lock()
	defer m.mu.Unlock()
	units := make([]model.Unit, 0, len(m.units))
	for _, unit := range m.units {
		units = append(units, *unit)
	}
	return units
}

func (m *Monitor) UnitCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.units)
}
