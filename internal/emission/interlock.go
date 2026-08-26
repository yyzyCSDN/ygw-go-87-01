package emission

import (
	"sync"

	"kilnoffgas/internal/model"
)

type Interlock struct {
	mu    sync.Mutex
	state model.InterlockState
	hold  string
}

func NewInterlock() *Interlock {
	return &Interlock{state: model.InterlockFree}
}

func (i *Interlock) State() model.InterlockState {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.state
}

func (i *Interlock) Lock(reason string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.state == model.InterlockLocked {
		return model.ErrInterlockHeld
	}
	i.state = model.InterlockLocked
	i.hold = reason
	return nil
}

func (i *Interlock) Release() {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.state == model.InterlockLocked {
		i.state = model.InterlockReleased
		i.hold = ""
	}
}

func (i *Interlock) Hold() string {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.hold
}
