package main

import (
	"net/http"
)

func (s *Server) handleProbe(w http.ResponseWriter, r *http.Request) {
	report := s.system.Process.BuildReport(s.system.Baghouse.PressureDrop())
	unit := s.system.Process.EmissionStatus("kiln-1-dedust")
	last, _ := s.system.Journal.Recorder().LastEntry()
	writeJSON(w, map[string]any{
		"report":      report,
		"unit":        unit,
		"last_record": last,
		"fan":         s.system.Fan.SnapshotView(),
		"health":      s.system.Process.Health(),
		"components":  s.system.Process.ComponentStates(),
	})
}
