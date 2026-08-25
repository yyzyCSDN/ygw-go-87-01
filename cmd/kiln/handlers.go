package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"kilnoffgas/internal/model"
)

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(value)
}

func buildStatus(system *System) StatusResponse {
	emissionValue := system.Process.EmissionValue("kiln-1-dedust")
	limit := system.Emission.Limit()
	return StatusResponse{
		ProcessState:   string(system.Process.State()),
		FanState:       string(system.Fan.State()),
		InterlockState: string(system.Interlock.State()),
		Emission:       emissionValue,
		OverLimit:      emissionValue > limit.Dedust,
		DedustCycles:   system.Dedust.Cycles(),
		DesulfSeq:      system.Desulf.DoseSeq(),
		DenoxSeq:       system.Denox.DoseSeq(),
		RecordSeq:      system.Journal.Seq(),
	}
}

func applyLimit(system *System, value string) error {
	limit, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return err
	}
	return system.Process.SetLimit(model.Limit{Dedust: limit, Desulf: limit, Denox: limit})
}

func parseFloatQuery(r *http.Request, key string) float64 {
	value, _ := strconv.ParseFloat(r.URL.Query().Get(key), 64)
	return value
}

func buildAlarms(system *System) []map[string]any {
	alarms := system.Process.Alarms()
	result := make([]map[string]any, 0, len(alarms))
	for _, alarm := range alarms {
		result = append(result, map[string]any{
			"unit":  alarm.UnitID,
			"value": alarm.Value,
			"limit": alarm.Limit,
			"level": alarm.Level,
		})
	}
	return result
}
