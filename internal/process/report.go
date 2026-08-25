package process

import "kilnoffgas/internal/model"

type Report struct {
	State          model.ProcessState
	Fan            model.FanState
	Interlock      model.InterlockState
	Manual         bool
	Units          int
	Alarms         int
	Exceeded       bool
	FanSpeed       int
	Airflow        float64
	DesulfRate     float64
	DenoxRate      float64
	RecordSeq      uint64
	BagPressure    float64
}

func (p *Process) BuildReport(pressure float64) Report {
	alarms := p.Alarms()
	recordSeq := uint64(0)
	if p.journal != nil {
		recordSeq = p.journal.Seq()
	}
	return Report{
		State:       p.State(),
		Fan:         p.fan.State(),
		Interlock:   p.interlock.State(),
		Manual:      p.fan.Manual(),
		Units:       len(p.emission.Units()),
		Alarms:      len(alarms),
		Exceeded:    p.emission.Exceeded(),
		FanSpeed:    p.FanSpeed(),
		Airflow:     p.FanAirflow(),
		DesulfRate:  p.DesulfRate(),
		DenoxRate:   p.DenoxRate(),
		RecordSeq:   recordSeq,
		BagPressure: pressure,
	}
}
