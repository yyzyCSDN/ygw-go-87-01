package main

import (
	"net/http"
	"time"

	"kilnoffgas/internal/dedust"
	"kilnoffgas/internal/model"
)

func (s *Server) handleAnalysis(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	writeJSON(w, map[string]any{
		"trend":       s.system.Emission.Trend(id),
		"rate":        s.system.Emission.RateOfChange(id),
		"readings":    s.system.Emission.ConsecutiveReadings(id),
		"exceedance":  s.system.Emission.ExceedanceDuration(id, s.system.Emission.Limit().Dedust),
		"max":         s.system.Emission.MaxReading(id),
		"avg":         s.system.Emission.AvgReading(id),
		"peak":        s.system.Emission.Peak(id),
		"trough":      s.system.Emission.Trough(id),
		"variance":    s.system.Emission.Variance(id),
		"stddev":      s.system.Emission.StdDev(id),
		"band":        s.system.Emission.Band(id),
		"bands":       s.system.Emission.BandCounts(),
		"band_exceed": s.system.Emission.Band(id).IsExceeded(),
		"band_label":  s.system.Emission.Band(id).Label(),
		"stable":      s.system.Emission.Stable(id),
		"snapshot_age": s.system.Emission.SnapshotAge().String(),
		"units":        s.system.Emission.UnitCount(),
		"recoveries":   s.system.Emission.Recoveries(),
	})
}

func (s *Server) handleCycle(w http.ResponseWriter, r *http.Request) {
	inlet := parseFloatQuery(r, "inlet")
	so2 := parseFloatQuery(r, "so2")
	nox := parseFloatQuery(r, "nox")
	result, err := s.system.Process.RunTreatment(r.Context(), inlet, so2, nox)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, result)
}

func (s *Server) handleGuard(w http.ResponseWriter, r *http.Request) {
	locked := s.system.Process.IsLocked()
	message := ""
	if locked {
		message = s.system.Process.InterlockHold()
	}
	writeJSON(w, map[string]any{
		"locked": locked,
		"hold":   message,
		"can_start": s.system.Process.CanTransition("treating"),
		"can_bypass": s.system.Process.CanTransition("bypass"),
	})
}

func (s *Server) handleFan(w http.ResponseWriter, r *http.Request) {
	elapsed := time.Duration(parseFloatQuery(r, "elapsed") * float64(time.Second))
	writeJSON(w, map[string]any{
		"state":    s.system.Fan.State(),
		"speed":    s.system.Fan.Speed(),
		"curve":    s.system.Fan.SpeedCurve(elapsed),
		"progress": s.system.Fan.RampProgress(),
		"airflow":  s.system.Fan.Airflow(),
		"expected": s.system.Fan.ExpectedSpeed(),
		"tolerance": s.system.Fan.SpeedTolerance(),
		"ramping":  s.system.Fan.InRampWindow(),
		"cache_version": s.system.Fan.CacheVersion(),
		"manual_version": s.system.Fan.ManualVersion(),
		"refreshed": s.system.Fan.RefreshCache("http").String(),
	})
}

func (s *Server) handleCleaning(w http.ResponseWriter, r *http.Request) {
	policy := dedust.DefaultCleaningPolicy()
	pressure := s.system.Baghouse.PressureDrop()
	writeJSON(w, map[string]any{
		"pressure":     pressure,
		"needs_clean":  policy.ShouldClean(pressure),
		"threshold":    policy.Threshold,
		"cycles":       s.system.Baghouse.Cycles(),
		"capacity":     s.system.Baghouse.Capacity(),
		"utilization":  s.system.Baghouse.Utilization(),
	})
}

func (s *Server) handleBalance(w http.ResponseWriter, r *http.Request) {
	so2 := parseFloatQuery(r, "so2")
	nox := parseFloatQuery(r, "nox")
	writeJSON(w, map[string]any{
		"desulf_efficiency": s.system.Desulf.RemovalEfficiency(),
		"denox_efficiency":  s.system.Denox.RemovalEfficiency(),
		"slurry":            s.system.Desulf.SlurryConsumption(so2),
		"ammonia":           s.system.Denox.AmmoniaConsumption(nox),
		"desulf_dose":       s.system.Desulf.Dose(),
		"denox_dose":        s.system.Denox.Dose(),
		"desulf_limit":      s.system.Desulf.Limit(),
		"denox_limit":       s.system.Denox.Limit(),
		"desulf_history":    len(s.system.Desulf.DoseHistory()),
		"denox_history":     len(s.system.Denox.DoseHistory()),
	})
}

func (s *Server) handleUnitState(w http.ResponseWriter, r *http.Request) {
	kind := model.UnitKind(r.URL.Query().Get("kind"))
	state := model.UnitState(r.URL.Query().Get("state"))
	if err := s.system.Process.SetUnitState(kind, state); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{"result": "ok"})
}

func (s *Server) handleRotate(w http.ResponseWriter, r *http.Request) {
	maxBytes := int64(parseFloatQuery(r, "max_bytes"))
	if maxBytes <= 0 {
		maxBytes = 1024 * 1024
	}
	before := s.system.Journal.Recorder().FileSize()
	err := s.system.Journal.Recorder().RotateBySize(maxBytes)
	writeJSON(w, map[string]any{
		"before":   before,
		"after":    s.system.Journal.Recorder().FileSize(),
		"archived": s.system.Journal.Recorder().ArchivedBytes(),
		"handles":  s.system.Journal.Handles(),
		"rotations": s.system.Journal.Recorder().Rotations(),
		"error":    errorString(err),
	})
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	first, last, ok := s.system.Emission.ReadingSpan(id)
	if !ok {
		writeJSON(w, map[string]any{"readings": []any{}})
		return
	}
	writeJSON(w, map[string]any{
		"first":    first,
		"last":     last,
		"readings": s.system.Emission.History(id),
	})
}

func (s *Server) handleRecordsLines(w http.ResponseWriter, r *http.Request) {
	lines, err := s.system.Journal.Recorder().ExportLines()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"lines": lines,
		"kinds": s.system.Journal.Recorder().KindCounts(),
	})
}

func (s *Server) handleScenario(w http.ResponseWriter, r *http.Request) {
	inlet := parseFloatQuery(r, "inlet")
	unitID := r.URL.Query().Get("unit")
	if unitID == "" {
		unitID = "kiln-1-dedust"
	}
	started := time.Now()
	result := s.system.Process.RunScenario(r.Context(), inlet, unitID)
	writeJSON(w, map[string]any{
		"result":   result,
		"elapsed":  s.system.Process.Elapsed(started).String(),
	})
}

func (s *Server) handleManual(w http.ResponseWriter, r *http.Request) {
	enabled := r.URL.Query().Get("enabled") == "1"
	s.system.Fan.SyncManual(enabled)
	if r.URL.Query().Get("reset_stable") == "1" {
		s.system.Emission.ResetStable(r.URL.Query().Get("unit"))
	}
	writeJSON(w, map[string]any{
		"manual": s.system.Fan.Manual(),
	})
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
