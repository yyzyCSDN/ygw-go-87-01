package fan

import (
	"context"
	"testing"
	"time"

	"kilnoffgas/internal/model"
)

func TestFanTimeoutRecovers(t *testing.T) {
	f := NewFan()
	if err := f.Start(); err != nil {
		t.Fatal(err)
	}
	if err := f.WaitReady(context.Background(), 20*time.Millisecond); err != model.ErrFanTimeout {
		t.Fatalf("wait ready error = %v, want timeout", err)
	}
	if f.State() != model.FanNormal {
		t.Fatalf("fan state after timeout = %s, want normal", f.State())
	}
	if err := f.Start(); err != nil {
		t.Fatalf("fan must be restartable after timeout: %v", err)
	}
}
