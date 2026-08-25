package emission

import (
	"encoding/json"

	"kilnoffgas/internal/model"
)

func (m *Monitor) History(id string) []model.Reading {
	m.mu.Lock()
	defer m.mu.Unlock()
	source := m.readings[id]
	history := make([]model.Reading, len(source))
	copy(history, source)
	return history
}

func (m *Monitor) HistoryJSON(id string) ([]byte, error) {
	return json.Marshal(m.History(id))
}

func (m *Monitor) ReadingSpan(id string) (model.Reading, model.Reading, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	history := m.readings[id]
	if len(history) == 0 {
		return model.Reading{}, model.Reading{}, false
	}
	return history[0], history[len(history)-1], true
}
