package emission

type Alarm struct {
	UnitID string
	Value  float64
	Limit  float64
	Level  string
}

func (m *Monitor) Alarms() []Alarm {
	m.mu.Lock()
	defer m.mu.Unlock()
	alarms := make([]Alarm, 0, len(m.units))
	for id, unit := range m.units {
		limit := m.limit.For(unit.Kind)
		if limit <= 0 || unit.Emission <= limit {
			continue
		}
		alarms = append(alarms, Alarm{
			UnitID: id,
			Value:  unit.Emission,
			Limit:  limit,
			Level:  "exceed",
		})
	}
	return alarms
}

func (m *Monitor) Exceeded() bool {
	return len(m.Alarms()) > 0
}

func (m *Monitor) MaxReading(id string) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	history := m.readings[id]
	if len(history) == 0 {
		return 0
	}
	maximum := history[0].Value
	for _, reading := range history[1:] {
		if reading.Value > maximum {
			maximum = reading.Value
		}
	}
	return maximum
}

func (m *Monitor) AvgReading(id string) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	history := m.readings[id]
	if len(history) == 0 {
		return 0
	}
	total := 0.0
	for _, reading := range history {
		total += reading.Value
	}
	return total / float64(len(history))
}

func (m *Monitor) ReadingCount(id string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.readings[id])
}

func (m *Monitor) ClearReadings(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.readings, id)
}

func (a Alarm) Exceeds() bool {
	return a.Level == "exceed" && a.Value > a.Limit
}
