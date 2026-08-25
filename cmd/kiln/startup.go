package main

import (
	"kilnoffgas/internal/dedust"
	"kilnoffgas/internal/denox"
	"kilnoffgas/internal/desulf"
	"kilnoffgas/internal/emission"
	"kilnoffgas/internal/fan"
	"kilnoffgas/internal/model"
	"kilnoffgas/internal/process"
	"kilnoffgas/internal/record"
)

type System struct {
	Process   *process.Process
	Fan       *fan.Fan
	Dedust    *dedust.Dedust
	Baghouse  *dedust.Baghouse
	Desulf    *desulf.Desulf
	Denox     *denox.Denox
	Emission  *emission.Monitor
	Interlock *emission.Interlock
	Journal   *record.Journal
}

func Build(dir string, cfg Config) *System {
	fanUnit := fan.NewFan()
	dedustUnit := dedust.NewDedust()
	baghouse := dedust.NewBaghouse(64)
	desulfUnit := desulf.NewDesulf()
	denoxUnit := denox.NewDenox()
	monitor := emission.NewMonitor()
	interlock := emission.NewInterlock()
	journal := record.NewJournal(dir)
	controller := process.NewProcess(process.Options{
		Fan:       fanUnit,
		Dedust:    dedustUnit,
		Desulf:    desulfUnit,
		Denox:     denoxUnit,
		Emission:  monitor,
		Interlock: interlock,
		Journal:   journal,
		ReadyWait: cfg.ReadyWait,
	})
	controller.SetLimit(model.Limit{Dedust: 30, Desulf: 200, Denox: 200})
	monitor.Register(model.Unit{ID: "kiln-1-dedust", Kind: model.UnitDedust, State: model.UnitStandby})
	monitor.Register(model.Unit{ID: "kiln-1-desulf", Kind: model.UnitDesulf, State: model.UnitStandby})
	monitor.Register(model.Unit{ID: "kiln-1-denox", Kind: model.UnitDenox, State: model.UnitStandby})
	return &System{
		Process:   controller,
		Fan:       fanUnit,
		Dedust:    dedustUnit,
		Baghouse:  baghouse,
		Desulf:    desulfUnit,
		Denox:     denoxUnit,
		Emission:  monitor,
		Interlock: interlock,
		Journal:   journal,
	}
}
