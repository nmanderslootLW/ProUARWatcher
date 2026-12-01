package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRotationAndCap(t *testing.T) {
	dir := t.TempDir()
	clock := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	var notes []string
	w := &Writer{Dir: dir, Host: "CONTOSO-CL01", MaxSize: 200, Keep: 3,
		Header: func() any { return map[string]string{"t": "header"} }, Note: func(s string) { notes = append(notes, s) },
		now: func() time.Time { clock = clock.Add(time.Second); return clock }}
	for i := 0; i < 40; i++ {
		if err := w.Write(map[string]any{"t": "start", "image": `C:\Program Files\Contoso\Ledger\ledger.exe`, "n": i}); err != nil {
			t.Fatal(err)
		}
	}
	w.Close()
	files, _ := filepath.Glob(filepath.Join(dir, "arw-CONTOSO-CL01-*.jsonl"))
	if len(files) != 3 {
		t.Fatalf("%d files, want 3", len(files))
	}
	if len(notes) == 0 {
		t.Fatal("no note for deleted files")
	}
	b, _ := os.ReadFile(files[0])
	if !strings.HasPrefix(string(b), `{"t":"header"}`+"\n") {
		t.Fatalf("file does not start with the header: %q", string(b)[:20])
	}
}
