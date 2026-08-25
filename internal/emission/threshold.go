package emission

type Band string

const (
	BandNormal   Band = "normal"
	BandWarning  Band = "warning"
	BandExceed   Band = "exceed"
	BandCritical Band = "critical"
)

func BandFor(value, limit float64) Band {
	if limit <= 0 {
		return BandNormal
	}
	ratio := value / limit
	switch {
	case ratio >= 1.5:
		return BandCritical
	case ratio >= 1.0:
		return BandExceed
	case ratio >= 0.8:
		return BandWarning
	default:
		return BandNormal
	}
}

func (m *Monitor) Band(id string) Band {
	m.mu.Lock()
	defer m.mu.Unlock()
	unit, ok := m.units[id]
	if !ok {
		return BandNormal
	}
	return BandFor(unit.Emission, m.limit.For(unit.Kind))
}

func (m *Monitor) BandCounts() map[Band]int {
	m.mu.Lock()
	defer m.mu.Unlock()
	counts := map[Band]int{BandNormal: 0, BandWarning: 0, BandExceed: 0, BandCritical: 0}
	for id := range m.units {
		counts[m.bandLocked(id)]++
	}
	return counts
}

func (m *Monitor) bandLocked(id string) Band {
	unit, ok := m.units[id]
	if !ok {
		return BandNormal
	}
	return BandFor(unit.Emission, m.limit.For(unit.Kind))
}

func (b Band) IsExceeded() bool {
	return b == BandExceed || b == BandCritical
}

func (b Band) Label() string {
	return string(b)
}
