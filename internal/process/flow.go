package process

import (
	"context"
	"time"

	"kilnoffgas/internal/model"
)

func (p *Process) Cycle(ctx context.Context, inlet float64, unitID string) error {
	if err := p.Start(ctx); err != nil {
		return err
	}
	_ = p.Treat(inlet)
	return p.Monitor(ctx, unitID)
}

func (p *Process) Recovery() error {
	p.emission.CaptureSnapshot()
	p.record("recover-capture", "process")
	p.emission.Recover()
	p.setState(model.ProcessTreating)
	p.record("recover", "process")
	return nil
}

func (p *Process) Idle() {
	p.setState(model.ProcessIdle)
	p.record("idle", "process")
}

func (p *Process) WaitIdle(ctx context.Context, timeout time.Duration) error {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		if p.State() == model.ProcessIdle {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return model.ErrFanTimeout
		case <-time.After(5 * time.Millisecond):
		}
	}
}
