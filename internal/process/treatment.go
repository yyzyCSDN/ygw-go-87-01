package process

import (
	"context"

	"kilnoffgas/internal/model"
)

type TreatmentResult struct {
	Inlet       float64
	DedustOut   float64
	DesulfOut   float64
	DenoxOut    float64
	Airflow     float64
	FanSpeed    int
	DesulfRate  float64
	DenoxRate   float64
	RecordSeq   uint64
	DurationMS  int64
}

func (p *Process) RunTreatment(ctx context.Context, inlet float64, so2 float64, nox float64) (TreatmentResult, error) {
	started := p.now()
	if err := p.Start(ctx); err != nil {
		return TreatmentResult{}, err
	}
	dedustOut := p.Treat(inlet)
	desulfOut := p.Desulfurize(so2)
	denoxOut := p.Denitrate(nox)
	seq := uint64(0)
	if p.journal != nil {
		seq = p.journal.Seq()
	}
	return TreatmentResult{
		Inlet:      inlet,
		DedustOut:  dedustOut,
		DesulfOut:  desulfOut,
		DenoxOut:   denoxOut,
		Airflow:    p.FanAirflow(),
		FanSpeed:   p.FanSpeed(),
		DesulfRate: p.DesulfRate(),
		DenoxRate:  p.DenoxRate(),
		RecordSeq:  seq,
		DurationMS: p.now().Sub(started).Milliseconds(),
	}, nil
}

func (p *Process) EmissionStatus(id string) model.Unit {
	unit := p.emission.Unit(id)
	if unit == nil {
		return model.Unit{ID: id, State: "missing"}
	}
	return *unit
}
