package process

import (
	"context"
	"strconv"
	"sync"
	"time"

	"kilnoffgas/internal/dedust"
	"kilnoffgas/internal/denox"
	"kilnoffgas/internal/desulf"
	"kilnoffgas/internal/emission"
	"kilnoffgas/internal/fan"
	"kilnoffgas/internal/model"
	"kilnoffgas/internal/record"
)

type Options struct {
	Fan       *fan.Fan
	Dedust    *dedust.Dedust
	Desulf    *desulf.Desulf
	Denox     *denox.Denox
	Emission  *emission.Monitor
	Interlock *emission.Interlock
	Journal   *record.Journal
	// ReadyWait is how long Start waits for the fan ready signal before
	// timing out. Defaults to 12s when unset.
	ReadyWait time.Duration
}

type Process struct {
	mu        sync.Mutex
	state     model.ProcessState
	fan       *fan.Fan
	dedust    *dedust.Dedust
	desulf    *desulf.Desulf
	denox     *denox.Denox
	emission  *emission.Monitor
	interlock *emission.Interlock
	journal   *record.Journal
	fanState  model.FanState
	lastFanVersion uint64
	readyWait time.Duration
	now       func() time.Time
}

func NewProcess(opts Options) *Process {
	p := &Process{
		state:     model.ProcessIdle,
		fan:       opts.Fan,
		dedust:    opts.Dedust,
		desulf:    opts.Desulf,
		denox:     opts.Denox,
		emission:  opts.Emission,
		interlock: opts.Interlock,
		journal:   opts.Journal,
		readyWait: opts.ReadyWait,
		now:       time.Now,
	}
	if p.readyWait <= 0 {
		p.readyWait = 12 * time.Second
	}
	if p.fan != nil {
		p.fanState = p.fan.State()
		p.fan.Subscribe(p)
		p.emission.SetFlowStable(func() bool { return p.fan.IsStable() })
	}
	return p
}

func (p *Process) State() model.ProcessState {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state
}

func (p *Process) setState(state model.ProcessState) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if state.Valid() {
		p.state = state
	}
}

func (p *Process) OnFanStateChange(old, next model.FanState) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.fanState = next
}

func (p *Process) FanState() model.FanState {
	if p.lastFanVersion != p.fan.CacheVersion() {
		p.fanState = p.fan.State()
		p.lastFanVersion = p.fan.CacheVersion()
	}
	return p.fanState
}

func (p *Process) RunFan(ctx context.Context, timeout time.Duration) error {
	if err := p.fan.Start(); err != nil {
		return err
	}
	if err := p.fan.WaitReady(ctx, timeout); err != nil {
		return err
	}
	return nil
}

func (p *Process) AutoDrive(next model.FanState) {
	if p.fan.Manual() {
		p.record("auto-skipped", "manual")
		return
	}
	p.fan.Drive(next)
	p.record("auto-drive", string(next))
}

func (p *Process) Start(ctx context.Context) error {
	if p.State() != model.ProcessIdle {
		return model.ErrFanBusy
	}
	p.setState(model.ProcessTreating)
	if err := p.RunFan(ctx, p.readyWait); err != nil {
		// Roll back the optimistic treating transition so the start can be
		// retried instead of being wedged by the idle guard on the next attempt.
		p.setState(model.ProcessIdle)
		p.record("start-failed", err.Error())
		return err
	}
	p.record("start", "treating")
	return nil
}

func (p *Process) Treat(inlet float64) float64 {
	outlet := p.dedust.Handle(inlet)
	p.record("treat", recordHash("dedust", strconv.FormatFloat(outlet, 'f', 4, 64)))
	return outlet
}

func (p *Process) Monitor(ctx context.Context, id string) error {
	p.setState(model.ProcessMonitoring)
	if err := p.emission.WaitStable(ctx, id, 10*time.Second); err != nil {
		return err
	}
	p.record("monitor", id)
	return nil
}

func (p *Process) Bypass() error {
	if err := p.emission.Bypass(); err != nil {
		p.record("bypass-failed", "valve")
		return err
	}
	if !p.emission.Bypassed() {
		p.record("bypass-failed", "valve-not-open")
		return model.ErrBypassFailed
	}
	if !p.emission.ValveOpened() {
		p.record("bypass-failed", "valve-stuck")
		return model.ErrBypassFailed
	}
	p.setState(model.ProcessBypass)
	p.record("bypass", "exceed")
	return nil
}

func (p *Process) Restore(id string) error {
	if err := p.emission.Restore(id); err != nil {
		p.record("restore-failed", id)
		return err
	}
	p.interlock.Release()
	p.record("restore-released", id)
	p.setState(model.ProcessTreating)
	p.record("restore", id)
	return nil
}

func (p *Process) SetLimit(limit model.Limit) error {
	if err := p.desulf.ApplyLimit(limit.Desulf); err != nil {
		return err
	}
	if err := p.denox.ApplyLimit(limit.Denox); err != nil {
		return err
	}
	p.emission.ApplyLimit(limit)
	return nil
}

func (p *Process) SetUnitState(kind model.UnitKind, state model.UnitState) error {
	switch kind {
	case model.UnitDedust:
		p.dedust.SetState(state)
	case model.UnitDesulf:
		p.desulf.SetState(state)
	case model.UnitDenox:
		p.denox.SetState(state)
	default:
		return model.ErrUnitNotFound
	}
	return nil
}

func (p *Process) EmissionValue(id string) float64 {
	value, err := p.emission.CheckUnit(id)
	if err != nil {
		p.record("emission-missing", id)
		return 0
	}
	return value
}

func (p *Process) LockInterlock(reason string) error {
	return p.interlock.Lock(reason)
}

func (p *Process) record(kind, payload string) {
	if p.journal == nil {
		return
	}
	_ = p.journal.Write(kind, payload)
}

func recordHash(kind, payload string) string {
	value := record.HashPayload(kind + ":" + payload)
	return payload + ":" + strconv.FormatUint(value, 10)
}
