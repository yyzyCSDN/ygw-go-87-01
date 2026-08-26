package record

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/cespare/xxhash/v2"

	"kilnoffgas/internal/model"
)

type Recorder struct {
	mu     sync.Mutex
	dir    string
	files  []*os.File
	seq    uint64
	rotations int
	closed bool
}

func NewRecorder(dir string) *Recorder {
	return &Recorder{dir: dir}
}

func openLog(dir string) (*os.File, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return os.OpenFile(filepath.Join(dir, "runtime.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
}

func (r *Recorder) current() *os.File {
	if len(r.files) == 0 {
		return nil
	}
	return r.files[len(r.files)-1]
}

func (r *Recorder) ensureOpenLocked() error {
	if r.closed {
		return model.ErrRecordClosed
	}
	if len(r.files) > 0 {
		return nil
	}
	file, err := openLog(r.dir)
	if err != nil {
		return err
	}
	r.files = append(r.files, file)
	return nil
}

func (r *Recorder) openLocked() error {
	if r.closed {
		return model.ErrRecordClosed
	}
	file, err := openLog(r.dir)
	if err != nil {
		return err
	}
	r.files = append(r.files, file)
	return nil
}

func (r *Recorder) closeHandleLocked() error {
	if len(r.files) == 0 {
		return nil
	}
	var firstErr error
	for _, file := range r.files {
		if err := file.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	r.files = nil
	return firstErr
}

func (r *Recorder) Append(entry model.RunEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	current := r.current()
	if current == nil {
		return model.ErrRecordClosed
	}
	r.seq++
	entry.Seq = r.seq
	line := fmt.Sprintf("%d|%s|%s\n", entry.Seq, entry.Kind, entry.Payload)
	_, err := current.WriteString(line)
	return err
}

func (r *Recorder) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	err := r.closeHandleLocked()
	r.closed = true
	return err
}

func (r *Recorder) Handles() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.files)
}

func (r *Recorder) Seq() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.seq
}

func (r *Recorder) Rotations() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rotations
}

func HashPayload(payload string) uint64 {
	return xxhash.Sum64String(payload)
}
