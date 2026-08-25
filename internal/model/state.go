package model

type ProcessState string

const (
	ProcessIdle       ProcessState = "idle"
	ProcessTreating   ProcessState = "treating"
	ProcessMonitoring ProcessState = "monitoring"
	ProcessBypass     ProcessState = "bypass"
)

func (p ProcessState) Valid() bool {
	switch p {
	case ProcessIdle, ProcessTreating, ProcessMonitoring, ProcessBypass:
		return true
	default:
		return false
	}
}

type FanState string

const (
	FanNormal  FanState = "normal"
	FanRamping FanState = "ramping"
	FanStable  FanState = "stable"
	FanFault   FanState = "fault"
)

func (f FanState) Valid() bool {
	switch f {
	case FanNormal, FanRamping, FanStable, FanFault:
		return true
	default:
		return false
	}
}

func (f FanState) String() string {
	return string(f)
}

type InterlockState string

const (
	InterlockFree     InterlockState = "free"
	InterlockLocked   InterlockState = "locked"
	InterlockReleased InterlockState = "released"
)

type UnitState string

const (
	UnitRunning   UnitState = "running"
	UnitStandby   UnitState = "standby"
	UnitFault     UnitState = "fault"
	UnitRecovered UnitState = "recovered"
)

func (u UnitState) Valid() bool {
	switch u {
	case UnitRunning, UnitStandby, UnitFault, UnitRecovered:
		return true
	default:
		return false
	}
}
