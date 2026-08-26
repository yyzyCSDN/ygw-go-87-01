package emission

import (
	"context"
	"testing"
	"time"

	"kilnoffgas/internal/model"
)

func TestEmissionWaitTimeoutHandled(t *testing.T) {
	m := NewMonitor()
	m.Register(model.Unit{ID: "kiln-1", Kind: model.UnitDedust, State: model.UnitRunning})
	if err := m.WaitStable(context.Background(), "kiln-1", 20*time.Millisecond); err == nil {
		t.Fatal("emission wait timeout must not be treated as stable")
	}
}
