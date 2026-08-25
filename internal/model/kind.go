package model

type UnitKind string

const (
	UnitDedust UnitKind = "dedust"
	UnitDesulf UnitKind = "desulf"
	UnitDenox  UnitKind = "denox"
)

func (k UnitKind) Valid() bool {
	switch k {
	case UnitDedust, UnitDesulf, UnitDenox:
		return true
	default:
		return false
	}
}
