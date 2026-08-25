package process

import (
	"encoding/json"

	"kilnoffgas/internal/model"
)

type Telemetry struct {
	State      model.ProcessState `json:"state"`
	Fan        model.FanState     `json:"fan"`
	Manual     bool               `json:"manual"`
	Snapshot   model.Snapshot     `json:"snapshot"`
	Airflow    float64            `json:"airflow"`
	FanSpeed   int                `json:"fan_speed"`
	DesulfRate float64            `json:"desulf_rate"`
	DenoxRate  float64            `json:"denox_rate"`
}

func (p *Process) Export() ([]byte, error) {
	telemetry := Telemetry{
		State:      p.State(),
		Fan:        p.fan.State(),
		Manual:     p.fan.Manual(),
		Snapshot:   p.Snapshot(),
		Airflow:    p.FanAirflow(),
		FanSpeed:   p.FanSpeed(),
		DesulfRate: p.DesulfRate(),
		DenoxRate:  p.DenoxRate(),
	}
	return json.Marshal(telemetry)
}
