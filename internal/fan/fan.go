package fan

import (
	"context"
	"sync"
	"time"

	"kilnoffgas/internal/model"
)

type Fan struct {
	mu             sync.Mutex
	state          model.FanState
	manual         bool
	ready          chan struct{}
	listeners      []StateListener
	cache          map[string]model.FanState
	pendingWaiters int
	version        uint64
	now            func() time.Time
}

func NewFan() *Fan {
	return &Fan{
		state: model.FanNormal,
		ready: make(chan struct{}),
		cache: make(map[string]model.FanState),
		now:   time.Now,
	}
}

func (f *Fan) State() model.FanState {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.state
}

func (f *Fan) SetState(next model.FanState) {
	f.mu.Lock()
	if !next.Valid() || f.state == next {
		f.mu.Unlock()
		return
	}
	old := f.state
	f.state = next
	f.version++
	f.invalidateCacheLocked()
	listeners := append([]StateListener(nil), f.listeners...)
	f.mu.Unlock()
	for _, listener := range listeners {
		listener.OnFanStateChange(old, next)
	}
}

func (f *Fan) CachedState(key string) model.FanState {
	f.mu.Lock()
	defer f.mu.Unlock()
	if value, ok := f.cache[key]; ok {
		return value
	}
	f.cache[key] = f.state
	return f.state
}

func (f *Fan) CacheVersion() uint64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.version
}

func (f *Fan) RefreshCache(key string) model.FanState {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cache[key] = f.state
	return f.state
}

func (f *Fan) InvalidateCache(key string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.cache, key)
}

func (f *Fan) invalidateCacheLocked() {
	f.cache = make(map[string]model.FanState)
}

func (f *Fan) Subscribe(listener StateListener) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listeners = append(f.listeners, listener)
}

func (f *Fan) Start() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.state == model.FanRamping {
		return model.ErrFanBusy
	}
	f.state = model.FanRamping
	f.ready = make(chan struct{})
	f.invalidateCacheLocked()
	return nil
}

func (f *Fan) WaitReady(ctx context.Context, timeout time.Duration) error {
	f.mu.Lock()
	if f.state != model.FanRamping {
		f.mu.Unlock()
		return model.ErrFanBusy
	}
	ready := f.ready
	f.pendingWaiters++
	f.mu.Unlock()

	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	select {
	case <-ready:
		f.finishWait()
		return nil
	case <-waitCtx.Done():
		f.timeoutWait()
		return model.ErrFanTimeout
	}
}

func (f *Fan) finishWait() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.pendingWaiters > 0 {
		f.pendingWaiters--
	}
	if f.state == model.FanRamping {
		f.state = model.FanStable
	}
}

func (f *Fan) timeoutWait() {
	f.mu.Lock()
	if f.pendingWaiters > 0 {
		f.pendingWaiters--
	}
	// Only the final waiter owns the timeout recovery: while other waiters are
	// still parked on the ready channel we must not tear it down beneath them.
	if f.state != model.FanRamping || f.pendingWaiters > 0 {
		f.mu.Unlock()
		return
	}
	// Ready confirmation never arrived within the timeout. Reset out of ramping
	// back to normal and hand out a fresh ready channel so the fan can start
	// again instead of being wedged in "starting".
	old := f.state
	f.state = model.FanNormal
	f.ready = make(chan struct{})
	f.version++
	f.invalidateCacheLocked()
	listeners := append([]StateListener(nil), f.listeners...)
	f.mu.Unlock()
	for _, listener := range listeners {
		listener.OnFanStateChange(old, model.FanNormal)
	}
}

func (f *Fan) SignalReady() {
	f.mu.Lock()
	ready := f.ready
	f.mu.Unlock()
	select {
	case <-ready:
	default:
		close(ready)
	}
}

func (f *Fan) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.state = model.FanNormal
	f.ready = make(chan struct{})
	f.pendingWaiters = 0
	f.invalidateCacheLocked()
}

func (f *Fan) SetManual(value bool) {
	f.mu.Lock()
	f.manual = value
	f.invalidateCacheLocked()
	f.mu.Unlock()
}

func (f *Fan) Drive(next model.FanState) {
	f.mu.Lock()
	if f.manual {
		f.mu.Unlock()
		return
	}
	if !next.Valid() || f.state == next {
		f.mu.Unlock()
		return
	}
	old := f.state
	f.state = next
	f.version++
	f.invalidateCacheLocked()
	listeners := append([]StateListener(nil), f.listeners...)
	f.mu.Unlock()
	for _, listener := range listeners {
		listener.OnFanStateChange(old, next)
	}
}

func (f *Fan) Manual() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.manual
}

func (f *Fan) SyncManual(value bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.manual = value
	f.version++
	f.invalidateCacheLocked()
}

func (f *Fan) ManualVersion() uint64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.version
}

func (f *Fan) IsStable() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.state == model.FanStable
}

func (f *Fan) PendingWaiters() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.pendingWaiters
}
