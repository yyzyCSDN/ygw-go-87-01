package emission

import (
	"testing"

	"kilnoffgas/internal/model"
)

func TestRecoveryUsesLatestSnapshot(t *testing.T) {
	m := NewMonitor()
	m.Register(model.Unit{ID: "kiln-1", Kind: model.UnitDedust, State: model.UnitFault})
	m.CaptureSnapshot()
	m.Register(model.Unit{ID: "kiln-1", Kind: model.UnitDedust, State: model.UnitRecovered})
	m.Recover()
	unit := m.Unit("kiln-1")
	if unit == nil || unit.State != model.UnitRecovered {
		t.Fatalf("recovery must keep latest recovered state, got %+v", unit)
	}
}
