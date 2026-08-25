package main

import (
	"net/http"
)

type Server struct {
	system    *System
	status    func() StatusResponse
	bypass    func() BypassResponse
	unit      func(string) UnitResponse
	limit     func(string) error
	telemetry func() ([]byte, error)
	alarms    func() []map[string]any
	records   func() map[string]int
	treat     func(float64, float64) map[string]float64
}

func NewServer(system *System, dir string) *Server {
	return &Server{
		system: system,
		status: func() StatusResponse {
			return buildStatus(system)
		},
		bypass: func() BypassResponse {
			err := system.Process.Bypass()
			message := ""
			if err != nil {
				message = err.Error()
			}
			return BypassResponse{Bypassed: system.Emission.Bypassed() && system.Emission.ValveOpened(), Error: message}
		},
		unit: func(id string) UnitResponse {
			unit, ok := system.Emission.SafeUnit(id)
			if !ok {
				return UnitResponse{ID: id, State: "missing", Emission: 0}
			}
			return UnitResponse{ID: id, State: string(unit.State), Emission: unit.Emission}
		},
		limit: func(value string) error {
			return applyLimit(system, value)
		},
		telemetry: func() ([]byte, error) {
			return system.Process.Export()
		},
		alarms: func() []map[string]any {
			return buildAlarms(system)
		},
		records: func() map[string]int {
			return system.Journal.Recorder().Summary()
		},
		treat: func(so2, nox float64) map[string]float64 {
			return map[string]float64{
				"so2_out":  system.Process.Desulfurize(so2),
				"nox_out":  system.Process.Denitrate(nox),
				"airflow":  system.Fan.Airflow(),
				"pressure": system.Baghouse.PressureDrop(),
			}
		},
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.status())
	})
	mux.HandleFunc("/api/bypass", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.bypass())
	})
	mux.HandleFunc("/api/unit", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.unit(r.URL.Query().Get("id")))
	})
	mux.HandleFunc("/api/limit", func(w http.ResponseWriter, r *http.Request) {
		if err := s.limit(r.URL.Query().Get("value")); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]string{"result": "ok"})
	})
	mux.HandleFunc("/api/telemetry", func(w http.ResponseWriter, r *http.Request) {
		data, err := s.telemetry()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write(data)
	})
	mux.HandleFunc("/api/alarms", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.alarms())
	})
	mux.HandleFunc("/api/records", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.records())
	})
	mux.HandleFunc("/api/treat", func(w http.ResponseWriter, r *http.Request) {
		so2 := parseFloatQuery(r, "so2")
		nox := parseFloatQuery(r, "nox")
		writeJSON(w, s.treat(so2, nox))
	})
	mux.HandleFunc("/api/baghouse", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{
			"pressure": s.system.Baghouse.PressureDrop(),
			"cycles":   s.system.Baghouse.Cycles(),
			"cleaned":  s.system.Baghouse.Clean(),
		})
	})
	mux.HandleFunc("/api/analysis", s.handleAnalysis)
	mux.HandleFunc("/api/cycle", s.handleCycle)
	mux.HandleFunc("/api/guard", s.handleGuard)
	mux.HandleFunc("/api/fan", s.handleFan)
	mux.HandleFunc("/api/cleaning", s.handleCleaning)
	mux.HandleFunc("/api/balance", s.handleBalance)
	mux.HandleFunc("/api/unit-state", s.handleUnitState)
	mux.HandleFunc("/api/rotate", s.handleRotate)
	mux.HandleFunc("/api/history", s.handleHistory)
	mux.HandleFunc("/api/records-lines", s.handleRecordsLines)
	mux.HandleFunc("/api/probe", s.handleProbe)
	mux.HandleFunc("/api/scenario", s.handleScenario)
	mux.HandleFunc("/api/manual", s.handleManual)
	mux.Handle("/", http.FileServer(http.Dir("web")))
	return mux
}
