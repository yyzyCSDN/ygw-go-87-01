package record

import (
	"encoding/json"
	"strings"

	"kilnoffgas/internal/model"
)

func (r *Recorder) ExportLines() ([]string, error) {
	entries, err := r.Replay()
	if err != nil {
		return nil, err
	}
	lines := make([]string, 0, len(entries))
	for _, entry := range entries {
		data, err := json.Marshal(entry)
		if err != nil {
			return nil, err
		}
		lines = append(lines, string(data))
	}
	return lines, nil
}

func (r *Recorder) KindCounts() map[string]int {
	return r.Summary()
}

func (r *Recorder) LastEntry() (model.RunEntry, bool) {
	entries, err := r.Replay()
	if err != nil || len(entries) == 0 {
		return model.RunEntry{}, false
	}
	return entries[len(entries)-1], true
}

func (r *Recorder) PayloadHash(payload string) uint64 {
	return HashPayload(strings.TrimSpace(payload))
}
