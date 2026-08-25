package process

import "kilnoffgas/internal/model"

var processTransitions = map[model.ProcessState][]model.ProcessState{
	model.ProcessIdle:       {model.ProcessTreating},
	model.ProcessTreating:   {model.ProcessMonitoring, model.ProcessIdle},
	model.ProcessMonitoring: {model.ProcessBypass, model.ProcessTreating, model.ProcessIdle},
	model.ProcessBypass:     {model.ProcessTreating, model.ProcessIdle},
}

func allowedTransition(from, to model.ProcessState) bool {
	for _, next := range processTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

func (p *Process) Transitions() map[model.ProcessState][]model.ProcessState {
	return processTransitions
}

func (p *Process) CanTransition(to model.ProcessState) bool {
	return allowedTransition(p.State(), to)
}
