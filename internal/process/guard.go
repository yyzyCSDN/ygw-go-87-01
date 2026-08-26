package process

import "kilnoffgas/internal/model"

func (p *Process) IsLocked() bool {
	return p.interlock.State() == model.InterlockLocked
}

func (p *Process) GuardStart() error {
	if p.interlock.State() == model.InterlockLocked {
		return model.ErrInterlockHeld
	}
	return nil
}

func (p *Process) ReleaseInterlock() {
	p.interlock.Release()
}

func (p *Process) InterlockHold() string {
	return p.interlock.Hold()
}
