package fan

import (
	"testing"

	"kilnoffgas/internal/model"
)

func TestFanCacheInvalidatedOnState(t *testing.T) {
	f := NewFan()
	_ = f.CachedState("process")
	f.SetState(model.FanFault)
	if got := f.CachedState("process"); got != model.FanFault {
		t.Fatalf("cached fan state = %s, want fault", got)
	}
}
