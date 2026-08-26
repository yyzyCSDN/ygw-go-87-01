package record

import "testing"

func TestRunHandleClosed(t *testing.T) {
	j := NewJournal(t.TempDir())
	t.Cleanup(func() { _ = j.Close() })
	if err := j.Write("start", "x"); err != nil {
		t.Fatal(err)
	}
	if err := j.Rotate(); err != nil {
		t.Fatal(err)
	}
	if err := j.Rotate(); err != nil {
		t.Fatal(err)
	}
	if j.Handles() > 1 {
		t.Fatalf("run record handle leak: %d open handles", j.Handles())
	}
}
