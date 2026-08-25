package process

import (
	"testing"

	"kilnoffgas/internal/dedust"
	"kilnoffgas/internal/denox"
	"kilnoffgas/internal/desulf"
	"kilnoffgas/internal/emission"
	"kilnoffgas/internal/fan"
	"kilnoffgas/internal/model"
)

func TestBypassErrorNotSwallowed(t *testing.T) {
	monitor := emission.NewMonitor()
	monitor.SetValveStuck(true)
	p := NewProcess(Options{
		Fan:       fan.NewFan(),
		Dedust:    dedust.NewDedust(),
		Desulf:    desulf.NewDesulf(),
		Denox:     denox.NewDenox(),
		Emission:  monitor,
		Interlock: emission.NewInterlock(),
	})
	if err := p.Bypass(); err == nil {
		t.Fatal("bypass error must not be swallowed")
	}
	if p.State() == model.ProcessBypass {
		t.Fatal("process must not enter bypass when the bypass valve failed")
	}
}
