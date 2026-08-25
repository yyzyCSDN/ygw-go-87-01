package fan

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"kilnoffgas/internal/model"
)

// TestWaitReadyTimeoutResetsFan reproduces the original defect: after the
// 12-second ready wait times out without a SignalReady, the fan stayed in
// "ramping" and Start() kept returning ErrFanBusy, so the fan could never be
// restarted. The fix must reset the fan back to "normal" on timeout so it can
// be started again.
func TestWaitReadyTimeoutResetsFan(t *testing.T) {
	f := NewFan()

	if err := f.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if got := f.State(); got != model.FanRamping {
		t.Fatalf("state after Start = %q, want %q", got, model.FanRamping)
	}

	// No SignalReady is ever called: the wait must time out.
	err := f.WaitReady(context.Background(), 25*time.Millisecond)
	if !errors.Is(err, model.ErrFanTimeout) {
		t.Fatalf("WaitReady err = %v, want ErrFanTimeout", err)
	}

	// The fan must no longer be wedged in ramping after the timeout.
	if got := f.State(); got != model.FanNormal {
		t.Fatalf("state after timeout = %q, want %q (reset, restartable)", got, model.FanNormal)
	}
	if f.PendingWaiters() != 0 {
		t.Fatalf("pendingWaiters after timeout = %d, want 0", f.PendingWaiters())
	}

	// Crucially, the fan must be restartable immediately after a timeout.
	if err := f.Start(); err != nil {
		t.Fatalf("Start after timeout: %v (fan is wedged in ramping)", err)
	}
	if got := f.State(); got != model.FanRamping {
		t.Fatalf("state after restart = %q, want %q", got, model.FanRamping)
	}

	// And a subsequent ready signal still completes the start normally.
	go func() <-chan struct{} {
		time.Sleep(5 * time.Millisecond)
		f.SignalReady()
		return nil
	}()
	if err := f.WaitReady(context.Background(), time.Second); err != nil {
		t.Fatalf("WaitReady after restart: %v", err)
	}
	if got := f.State(); got != model.FanStable {
		t.Fatalf("state after restart ready = %q, want %q", got, model.FanStable)
	}
}

// TestWaitReadySignalSucceeds guards the normal path so the timeout-reset
// logic does not regress the success case.
func TestWaitReadySignalSucceeds(t *testing.T) {
	f := NewFan()
	if err := f.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}

	go func() {
		time.Sleep(5 * time.Millisecond)
		f.SignalReady()
	}()

	if err := f.WaitReady(context.Background(), time.Second); err != nil {
		t.Fatalf("WaitReady: %v", err)
	}
	if got := f.State(); got != model.FanStable {
		t.Fatalf("state = %q, want %q", got, model.FanStable)
	}
	if f.PendingWaiters() != 0 {
		t.Fatalf("pendingWaiters = %d, want 0", f.PendingWaiters())
	}
}

// recordingListener captures state transitions for the timeout-reset path.
type recordingListener struct {
	mu     sync.Mutex
	events []string
}

func (l *recordingListener) OnFanStateChange(old, next model.FanState) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, string(old)+"->"+string(next))
}

func (l *recordingListener) joined() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.events, ",")
}

// TestTimeoutNotifiesListener confirms the reset emits a state-change event so
// downstream subscribers (e.g. the process) observe the fan leaving ramping.
func TestTimeoutNotifiesListener(t *testing.T) {
	f := NewFan()
	l := &recordingListener{}
	f.Subscribe(l)

	if err := f.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := f.WaitReady(context.Background(), 20*time.Millisecond); err == nil {
		t.Fatal("WaitReady unexpectedly succeeded")
	}

	if got := l.joined(); !strings.Contains(got, "ramping->normal") {
		t.Fatalf("listener events = %q, want a ramping->normal transition", got)
	}
}
