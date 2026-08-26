package record

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"kilnoffgas/internal/model"
)

func (r *Recorder) Replay() ([]model.RunEntry, error) {
	r.mu.Lock()
	path := filepath.Join(r.dir, "runtime.log")
	r.mu.Unlock()
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer file.Close()

	entries := make([]model.RunEntry, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		entry, ok := parseRunEntry(scanner.Text())
		if ok {
			entries = append(entries, entry)
		}
	}
	return entries, scanner.Err()
}

func (r *Recorder) Query(kind string) []model.RunEntry {
	entries, err := r.Replay()
	if err != nil {
		return nil
	}
	matched := make([]model.RunEntry, 0)
	for _, entry := range entries {
		if entry.Kind == kind {
			matched = append(matched, entry)
		}
	}
	return matched
}

func (r *Recorder) Summary() map[string]int {
	entries, err := r.Replay()
	if err != nil {
		return map[string]int{}
	}
	counts := make(map[string]int)
	for _, entry := range entries {
		counts[entry.Kind]++
	}
	return counts
}

func parseRunEntry(line string) (model.RunEntry, bool) {
	parts := strings.SplitN(line, "|", 3)
	if len(parts) != 3 {
		return model.RunEntry{}, false
	}
	seq, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return model.RunEntry{}, false
	}
	return model.RunEntry{
		Seq:     seq,
		Kind:    parts[1],
		Payload: strings.TrimSpace(parts[2]),
		At:      time.Time{},
	}, true
}
