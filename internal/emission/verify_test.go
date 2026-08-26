package emission

import (
	"errors"
	"testing"

	"kilnoffgas/internal/model"
)

func TestRestoreWritebackErrorNotSwallowed(t *testing.T) {
	m := NewMonitor()
	m.SetWriteback(func(id string, state model.UnitState) error {
		return errors.New("disk full")
	})
	m.Register(model.Unit{ID: "kiln-1", Kind: model.UnitDedust, State: model.UnitFault})
	if err := m.Restore("kiln-1"); err == nil {
		t.Fatal("restore writeback error must not be swallowed")
	}
}
