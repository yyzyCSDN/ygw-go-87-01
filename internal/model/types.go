package model

import "time"

type Dose struct {
	Limit float64
	Rate  float64
	Seq   int
}

type Unit struct {
	ID        string
	Kind      UnitKind
	State     UnitState
	Emission  float64
	Dose      Dose
	Manual    bool
	Recovered bool
	UpdatedAt time.Time
}

type Reading struct {
	UnitID string
	Value  float64
	At     time.Time
}

type Snapshot struct {
	Units      map[string]Unit
	CapturedAt time.Time
}

type RunEntry struct {
	Seq     uint64
	Kind    string
	Payload string
	At      time.Time
}

type Limit struct {
	Dedust float64
	Desulf float64
	Denox  float64
}

func (l Limit) For(kind UnitKind) float64 {
	switch kind {
	case UnitDedust:
		return l.Dedust
	case UnitDesulf:
		return l.Desulf
	case UnitDenox:
		return l.Denox
	default:
		return 0
	}
}
