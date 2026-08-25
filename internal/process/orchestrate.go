package process

import "kilnoffgas/internal/emission"

func (p *Process) Desulfurize(so2 float64) float64 {
	return p.desulf.Remove(so2)
}

func (p *Process) Denitrate(nox float64) float64 {
	return p.denox.Remove(nox)
}

func (p *Process) HandleExceedance(id string) error {
	if err := p.LockInterlock("emission-exceed"); err != nil {
		return err
	}
	return p.Bypass()
}

func (p *Process) RecoverFault(id string) error {
	return p.Restore(id)
}

func (p *Process) FanAirflow() float64 {
	return p.fan.Airflow()
}

func (p *Process) FanSpeed() int {
	return p.fan.Speed()
}

func (p *Process) Alarms() []emission.Alarm {
	return p.emission.Alarms()
}

func (p *Process) DesulfRate() float64 {
	return p.desulf.Rate()
}

func (p *Process) DenoxRate() float64 {
	return p.denox.Rate()
}
