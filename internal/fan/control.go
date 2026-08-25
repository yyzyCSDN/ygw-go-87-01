package fan

import "time"

func (f *Fan) SpeedCurve(elapsed time.Duration) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.state != "ramping" {
		return f.SpeedLocked()
	}
	seconds := elapsed.Seconds()
	if seconds <= 0 {
		return 10
	}
	speed := int(seconds * 18)
	if speed > 100 {
		speed = 100
	}
	return speed
}

func (f *Fan) SpeedLocked() int {
	switch f.state {
	case "stable":
		return 100
	case "fault":
		return 0
	default:
		return 0
	}
}

func (f *Fan) RampProgress() float64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.state != "ramping" {
		return 1
	}
	return 0.5
}

func (f *Fan) ExpectedSpeed() int {
	return 100
}

func (f *Fan) SpeedTolerance() int {
	return 3
}

func (f *Fan) InRampWindow() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.state == "ramping" && f.pendingWaiters > 0
}
