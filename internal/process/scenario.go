package process

import (
	"context"
	"time"

	"kilnoffgas/internal/model"
)

type ScenarioStep struct {
	Name   string
	State  model.ProcessState
	Fan    model.FanState
	Locked bool
	Error  string
}

type ScenarioResult struct {
	Steps     []ScenarioStep
	Final     model.ProcessState
	FanState  model.FanState
	Bypassed  bool
	Restored  bool
	ElapsedMS int64
}

func (p *Process) RunScenario(ctx context.Context, inlet float64, unitID string) ScenarioResult {
	started := p.now()
	result := ScenarioResult{}

	if err := p.GuardStart(); err != nil {
		result.Steps = append(result.Steps, ScenarioStep{Name: "guard", Error: err.Error()})
	}
	if err := p.Start(ctx); err != nil {
		result.Steps = append(result.Steps, ScenarioStep{Name: "start", Error: err.Error()})
	} else {
		result.Steps = append(result.Steps, ScenarioStep{Name: "start", State: p.State(), Fan: p.fan.State()})
	}

	_ = p.Treat(inlet)
	result.Steps = append(result.Steps, ScenarioStep{Name: "treat", State: p.State(), Fan: p.fan.State()})

	if p.emission.Exceeded() {
		if err := p.HandleExceedance(unitID); err != nil {
			result.Steps = append(result.Steps, ScenarioStep{Name: "exceed", Error: err.Error()})
		} else {
			result.Steps = append(result.Steps, ScenarioStep{Name: "exceed", State: p.State(), Locked: p.IsLocked()})
		}
	}

	if p.IsLocked() {
		if err := p.RecoverFault(unitID); err != nil {
			result.Steps = append(result.Steps, ScenarioStep{Name: "restore", Error: err.Error()})
		} else {
			result.Restored = true
			result.Steps = append(result.Steps, ScenarioStep{Name: "restore", State: p.State(), Fan: p.fan.State()})
		}
	}

	result.Final = p.State()
	result.FanState = p.fan.State()
	result.Bypassed = p.emission.Bypassed()
	result.ElapsedMS = p.now().Sub(started).Milliseconds()
	return result
}

func (p *Process) Elapsed(started time.Time) time.Duration {
	return p.now().Sub(started)
}
