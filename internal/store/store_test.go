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
	w := &Writer{Dir: dir, Host: "CONTOSO-CL01", MaxSize: 200, MaxTotal: 650,
		Header: func() any { return map[string]string{"t": "header"} }, Note: func(s string) { notes = append(notes, s) },
		now: func() time.Time { clock = clock.Add(time.Second); return clock }}
	for i := 0; i < 40; i++ {
		if err := w.Write(map[string]any{"t": "start", "image": `C:\Program Files\Contoso\Ledger\ledger.exe`, "n": i}); err != nil {
			t.Fatal(err)
		}
	}
	w.Close()
	files, _ := filepath.Glob(filepath.Join(dir, "arw-CONTOSO-CL01-*.jsonl"))
	var total int64
	for _, f := range files {
		fi, _ := os.Stat(f)
		total += fi.Size()
	}
	if len(files) < 2 || total > 650+200 {
		t.Fatalf("%d files, %d bytes: cap of 650 not kept", len(files), total)
	}
	if len(notes) == 0 {
		t.Fatal("no note for deleted files")
	}
	b, _ := os.ReadFile(files[0])
	if !strings.HasPrefix(string(b), `{"t":"header"}`+"\n") {
		t.Fatalf("file does not start with the header: %q", string(b)[:20])
	}
}

func TestRestartsDoNotDeleteSmallFiles(t *testing.T) {
	dir := t.TempDir()
	clock := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	for i := 0; i < 20; i++ { // 20 service restarts, each writing one record to a new file
		w := &Writer{Dir: dir, Host: "CONTOSO-CL01", MaxSize: 1 << 20, MaxTotal: 1 << 20,
			now: func() time.Time { clock = clock.Add(time.Minute); return clock }}
		if err := w.Write(map[string]any{"t": "start", "n": i}); err != nil {
			t.Fatal(err)
		}
		w.Close()
	}
	files, _ := filepath.Glob(filepath.Join(dir, "arw-CONTOSO-CL01-*.jsonl"))
	if len(files) != 20 {
		t.Fatalf("%d files, want all 20", len(files))
	}
}
