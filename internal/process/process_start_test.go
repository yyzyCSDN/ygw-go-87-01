package process

import (
	"context"
	"errors"
	"testing"
	"time"

	"kilnoffgas/internal/dedust"
	"kilnoffgas/internal/denox"
	"kilnoffgas/internal/desulf"
	"kilnoffgas/internal/emission"
	"kilnoffgas/internal/fan"
	"kilnoffgas/internal/model"
)

func newTestProcess(t *testing.T) *Process {
	t.Helper()
	fanUnit := fan.NewFan()
	monitor := emission.NewMonitor()
	p := NewProcess(Options{
		Fan:       fanUnit,
		Dedust:    dedust.NewDedust(),
		Desulf:    desulf.NewDesulf(),
		Denox:     denox.NewDenox(),
		Emission:  monitor,
		Interlock: emission.NewInterlock(),
		ReadyWait: 30 * time.Millisecond,
	})
	return p
}

// TestStartFanTimeoutResetsAndRetries reproduces the reported stall: when the
// fan's ready wait times out, the fan used to stay "ramping" and the process
// stayed "treating", so nothing could restart. After the fix, both must roll
// back and Start must succeed on retry once SignalReady is produced.
func TestStartFanTimeoutResetsAndRetries(t *testing.T) {
	p := newTestProcess(t)
	ctx := context.Background()

	// No SignalReady ever arrives, so Start times out.
	if err := p.Start(ctx); !errors.Is(err, model.ErrFanTimeout) {
		t.Fatalf("Start err = %v, want ErrFanTimeout", err)
	}

	// Fan must be reset and restartable, not wedged in ramping.
	if got := p.fan.State(); got != model.FanNormal {
		t.Fatalf("fan state after timeout = %q, want %q", got, model.FanNormal)
	}
	// Process must roll back to idle so the start guard does not block retries.
	if got := p.State(); got != model.ProcessIdle {
		t.Fatalf("process state after timeout = %q, want %q", got, model.ProcessIdle)
	}
	if p.fan.PendingWaiters() != 0 {
		t.Fatalf("pendingWaiters after timeout = %d, want 0", p.fan.PendingWaiters())
	}

	// Retry the full Start: drive it to completion by signalling ready in the
	// background while Start blocks on WaitReady.
	go func() {
		time.Sleep(10 * time.Millisecond)
		p.fan.SignalReady()
	}()

	// Use a short timeout to surface a regression as a fast failure instead of
	// hanging the suite if the fan stays wedged.
	done := make(chan error, 1)
	go func() { done <- p.Start(ctx) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Start retry: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Start retry hung: fan wedged after timeout")
	}

	if got := p.fan.State(); got != model.FanStable {
		t.Fatalf("fan state after retry = %q, want %q", got, model.FanStable)
	}
	if got := p.State(); got != model.ProcessTreating {
		t.Fatalf("process state after retry = %q, want %q", got, model.ProcessTreating)
	}
}

// TestStartWhileTreatingBlocked confirms the idle guard still rejects a second
// concurrent start once the process has transitioned to treating (regression
// guard for the rollback change — it must not open the door to double-start).
func TestStartWhileTreatingBlocked(t *testing.T) {
	p := newTestProcess(t)
	ctx := context.Background()

	go func() {
		time.Sleep(10 * time.Millisecond)
		p.fan.SignalReady()
	}()
	if err := p.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	// Fan is now stable; process is treating. A second Start must be rejected
	// because the process is no longer idle.
	if err := p.Start(ctx); err == nil {
		t.Fatal("second Start succeeded; want error (process not idle)")
	}
}
