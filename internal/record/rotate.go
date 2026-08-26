package record

import (
	"os"
	"path/filepath"
)

func (r *Recorder) FileSize() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	path := filepath.Join(r.dir, "runtime.log")
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}

func (r *Recorder) RotateBySize(maxBytes int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.closeHandleLocked(); err != nil {
		return err
	}
	path := filepath.Join(r.dir, "runtime.log")
	info, err := os.Stat(path)
	if err != nil {
		return r.openLocked()
	}
	if info.Size() < maxBytes {
		return r.openLocked()
	}
	backup := filepath.Join(r.dir, "runtime.prev.log")
	_ = os.Remove(backup)
	if err := os.Rename(path, backup); err != nil {
		return err
	}
	return r.openLocked()
}

func (r *Recorder) ArchivedBytes() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	path := filepath.Join(r.dir, "runtime.prev.log")
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}
