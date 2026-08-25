package record

import (
	"sync"
	"time"

	"kilnoffgas/internal/model"
)

type Journal struct {
	mu       sync.Mutex
	recorder *Recorder
	now      func() time.Time
}

func NewJournal(dir string) *Journal {
	return &Journal{
		recorder: NewRecorder(dir),
		now:      time.Now,
	}
}

func (j *Journal) Write(kind, payload string) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.recorder.ensureOpenLocked(); err != nil {
		return err
	}
	return j.recorder.Append(model.RunEntry{
		Kind:    kind,
		Payload: payload,
		At:      j.now().UTC(),
	})
}

func (j *Journal) Rotate() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.recorder.closeHandleLocked(); err != nil {
		return err
	}
	if err := j.recorder.openLocked(); err != nil {
		return err
	}
	j.recorder.rotations++
	return nil
}

func (j *Journal) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.recorder.Close()
}

func (j *Journal) Handles() int {
	return j.recorder.Handles()
}

func (j *Journal) Seq() uint64 {
	return j.recorder.Seq()
}

func (j *Journal) Recorder() *Recorder {
	return j.recorder
}
