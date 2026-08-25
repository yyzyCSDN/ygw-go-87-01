package fan

import "kilnoffgas/internal/model"

type Snapshot struct {
	State    model.FanState
	Manual   bool
	Speed    int
	Airflow  float64
	Waiters  int
}

func (f *Fan) SnapshotView() Snapshot {
	f.mu.Lock()
	defer f.mu.Unlock()
	return Snapshot{
		State:   f.state,
		Manual:  f.manual,
		Speed:   f.SpeedLocked(),
		Airflow: float64(f.SpeedLocked()) * 0.18,
		Waiters: f.pendingWaiters,
	}
}
