package desulf

import "testing"

func TestDoseSeqRedispatchedOnLimit(t *testing.T) {
	d := NewDesulf()
	if err := d.ApplyLimit(100); err != nil {
		t.Fatal(err)
	}
	first := d.DoseSeq()
	if err := d.ApplyLimit(50); err != nil {
		t.Fatal(err)
	}
	second := d.DoseSeq()
	if second <= first {
		t.Fatalf("dose seq after limit switch = %d, want > %d", second, first)
	}
	if d.Dose().Limit != 50 {
		t.Fatalf("dose limit = %v, want 50", d.Dose().Limit)
	}
}
