package process

import "kilnoffgas/internal/model"

type Health struct {
	FanOK      bool
	DedustOK   bool
	DesulfOK   bool
	DenoxOK    bool
	EmissionOK bool
	Interlock  model.InterlockState
	Degraded   bool
}

func (p *Process) Health() Health {
	fanOK := p.fan.State() != model.FanFault
	dedustOK := p.dedust.State() != model.UnitFault
	desulfOK := p.desulf.State() != model.UnitFault
	denoxOK := p.denox.State() != model.UnitFault
	emissionOK := !p.emission.Exceeded()
	health := Health{
		FanOK:      fanOK,
		DedustOK:   dedustOK,
		DesulfOK:   desulfOK,
		DenoxOK:    denoxOK,
		EmissionOK: emissionOK,
		Interlock:  p.interlock.State(),
	}
	health.Degraded = !(fanOK && dedustOK && desulfOK && denoxOK && emissionOK)
	return health
}

func (p *Process) ComponentStates() map[string]string {
	return map[string]string{
		"process":  string(p.State()),
		"fan":      string(p.fan.State()),
		"dedust":   string(p.dedust.State()),
		"desulf":   string(p.desulf.State()),
		"denox":    string(p.denox.State()),
		"interlock": string(p.interlock.State()),
	}
}
