package emission

import "math"

type Trend string

const (
	TrendRising  Trend = "rising"
	TrendFalling Trend = "falling"
	TrendStable  Trend = "stable"
	TrendUnknown Trend = "unknown"
)

func (m *Monitor) RateOfChange(id string) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	history := m.readings[id]
	if len(history) < 2 {
		return 0
	}
	last := history[len(history)-1]
	prev := history[len(history)-2]
	if last.At.Equal(prev.At) {
		return 0
	}
	return (last.Value - prev.Value) / last.At.Sub(prev.At).Seconds()
}

func (m *Monitor) Trend(id string) Trend {
	rate := m.RateOfChange(id)
	if rate > 0.05 {
		return TrendRising
	}
	if rate < -0.05 {
		return TrendFalling
	}
	return TrendStable
}

func (m *Monitor) ExceedanceDuration(id string, limit float64) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	history := m.readings[id]
	count := 0
	for index := len(history) - 1; index >= 0; index-- {
		if history[index].Value <= limit {
			break
		}
		count++
	}
	return count
}

func (m *Monitor) ConsecutiveReadings(id string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.readings[id])
}

func (m *Monitor) Peak(id string) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	history := m.readings[id]
	if len(history) == 0 {
		return 0
	}
	peak := history[0].Value
	for _, reading := range history[1:] {
		if reading.Value > peak {
			peak = reading.Value
		}
	}
	return peak
}

func (m *Monitor) Trough(id string) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	history := m.readings[id]
	if len(history) == 0 {
		return 0
	}
	trough := history[0].Value
	for _, reading := range history[1:] {
		if reading.Value < trough {
			trough = reading.Value
		}
	}
	return trough
}

func (m *Monitor) Variance(id string) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	history := m.readings[id]
	if len(history) < 2 {
		return 0
	}
	total := 0.0
	for _, reading := range history {
		total += reading.Value
	}
	mean := total / float64(len(history))
	sum := 0.0
	for _, reading := range history {
		delta := reading.Value - mean
		sum += delta * delta
	}
	return sum / float64(len(history))
}

func (m *Monitor) StdDev(id string) float64 {
	return math.Sqrt(m.Variance(id))
}
