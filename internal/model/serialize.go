package model

import (
	"encoding/json"
	"time"
)

func (s Snapshot) MarshalJSON() ([]byte, error) {
	type snapshotJSON struct {
		Units      map[string]Unit `json:"units"`
		CapturedAt time.Time       `json:"captured_at"`
	}
	return json.Marshal(snapshotJSON{Units: s.Units, CapturedAt: s.CapturedAt})
}

func (s *Snapshot) UnmarshalJSON(data []byte) error {
	type snapshotJSON struct {
		Units      map[string]Unit `json:"units"`
		CapturedAt time.Time       `json:"captured_at"`
	}
	var raw snapshotJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	s.Units = raw.Units
	s.CapturedAt = raw.CapturedAt
	return nil
}

func (r RunEntry) MarshalJSON() ([]byte, error) {
	type runEntryJSON struct {
		Seq     uint64    `json:"seq"`
		Kind    string    `json:"kind"`
		Payload string    `json:"payload"`
		At      time.Time `json:"at"`
	}
	return json.Marshal(runEntryJSON{Seq: r.Seq, Kind: r.Kind, Payload: r.Payload, At: r.At})
}
