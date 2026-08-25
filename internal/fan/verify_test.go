package fan

import (
	"testing"

	"kilnoffgas/internal/model"
)

func TestManualStateSyncedToAuto(t *testing.T) {
	f := NewFan()
	f.SetManual(true)
	f.Drive(model.FanStable)
	if f.State() != model.FanNormal {
		t.Fatalf("manual must not be overridden by auto drive, state = %s", f.State())
	}
	f.SetManual(false)
	f.Drive(model.FanStable)
	if f.State() != model.FanStable {
		t.Fatalf("auto drive must apply after manual cleared, state = %s", f.State())
	}
}
