package fan

import "kilnoffgas/internal/model"

func (f *Fan) Speed() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch f.state {
	case model.FanStable:
		return 100
	case model.FanRamping:
		return 55
	case model.FanFault:
		return 0
	default:
		return 0
	}
}

func (f *Fan) Airflow() float64 {
	return float64(f.Speed()) * 0.18
}

func (f *Fan) RampTo(target model.FanState) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.manual {
		return
	}
	if target == model.FanStable && f.state == model.FanNormal {
		f.state = model.FanRamping
		f.invalidateCacheLocked()
		return
	}
	if target.Valid() && f.state != target {
		f.state = target
		f.invalidateCacheLocked()
	}
}

func (f *Fan) Fault() {
	f.SetState(model.FanFault)
}
