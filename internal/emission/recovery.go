package emission

import (
	"time"

	"kilnoffgas/internal/model"
)

func (m *Monitor) CaptureSnapshot() model.Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	snapshot := m.snapshotLocked()
	m.boot = snapshot
	return snapshot
}

func (m *Monitor) snapshotLocked() model.Snapshot {
	units := make(map[string]model.Unit, len(m.units))
	for id, unit := range m.units {
		units[id] = *unit
	}
	return model.Snapshot{Units: units, CapturedAt: m.now().UTC()}
}

func (m *Monitor) Recover() {
	m.mu.Lock()
	defer m.mu.Unlock()
	snapshot := m.snapshotLocked()
	if snapshot.CapturedAt.IsZero() {
		return
	}
	if len(snapshot.Units) == 0 {
		return
	}
	m.recoveries++
	m.units = make(map[string]*model.Unit, len(snapshot.Units))
	for id, unit := range snapshot.Units {
		if !unit.Kind.Valid() {
			continue
		}
		copy := unit
		m.units[id] = &copy
	}
}

func (m *Monitor) Recoveries() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.recoveries
}

func (m *Monitor) RecoverFrom(snapshot model.Snapshot) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rebuildFromLocked(snapshot)
}

func (m *Monitor) rebuildFromLocked(snapshot model.Snapshot) {
	m.units = make(map[string]*model.Unit, len(snapshot.Units))
	for id, unit := range snapshot.Units {
		copy := unit
		m.units[id] = &copy
	}
}

func (m *Monitor) SnapshotAge() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.boot.CapturedAt.IsZero() {
		return 0
	}
	return m.now().UTC().Sub(m.boot.CapturedAt)
}
