// Package store writes the collector's JSON lines (UTF-8, one object per line) with rotation by size and a cap on
// the total size of all files, each file starting with a header record.
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Writer appends records to arw-<host>-<UTC stamp>.jsonl in Dir.
type Writer struct {
	Dir      string
	Host     string
	MaxSize  int64 // bytes per file
	MaxTotal int64 // bytes for all files together; the oldest files are deleted at rotation when exceeded (0: no cap)
	Header   func() any
	Note     func(string)

	mu   sync.Mutex
	f    *os.File
	size int64
	now  func() time.Time
}

// Write appends one record.
func (w *Writer) Write(rec any) error {
	b, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil || w.size+int64(len(b)) > w.MaxSize {
		if err := w.rotate(); err != nil {
			return err
		}
	}
	n, err := w.f.Write(b)
	w.size += int64(n)
	return err
}

func (w *Writer) rotate() error {
	if w.f != nil {
		w.f.Close()
		w.f = nil
	}
	now := time.Now
	if w.now != nil {
		now = w.now
	}
	name := filepath.Join(w.Dir, fmt.Sprintf("arw-%s-%s.jsonl", w.Host, now().UTC().Format("20060102T150405.000Z")))
	f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	if err != nil {
		return err
	}
	w.f, w.size = f, 0
	w.prune()
	if w.Header != nil {
		hb, _ := json.Marshal(w.Header())
		n, err := w.f.Write(append(hb, '\n'))
		w.size += int64(n)
		return err
	}
	return nil
}

func (w *Writer) prune() {
	if w.MaxTotal <= 0 {
		return
	}
	files, _ := filepath.Glob(filepath.Join(w.Dir, "arw-"+w.Host+"-*.jsonl"))
	sort.Strings(files) // the UTC stamp in the name sorts by time
	sizes := make([]int64, len(files))
	var total int64
	for i, f := range files {
		if fi, err := os.Stat(f); err == nil {
			sizes[i] = fi.Size()
			total += sizes[i]
		}
	}
	// A count cap lost data: every service restart starts a new, small file. Only size counts; the newest file (the
	// one just opened) is never deleted.
	for i := 0; i < len(files)-1 && total > w.MaxTotal; i++ {
		if os.Remove(files[i]) == nil {
			total -= sizes[i]
			if w.Note != nil {
				w.Note("size cap reached, deleted " + filepath.Base(files[i]))
			}
		}
	}
}

// Close closes the current file.
func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil {
		return nil
	}
	err := w.f.Close()
	w.f = nil
	return err
}
