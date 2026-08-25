package process

import "kilnoffgas/internal/model"

func (p *Process) Snapshot() model.Snapshot {
	return p.emission.CaptureSnapshot()
}

func (p *Process) RestoreFrom(snapshot model.Snapshot) {
	p.emission.RecoverFrom(snapshot)
	p.setState(model.ProcessTreating)
	p.record("restore-snapshot", "process")
}
