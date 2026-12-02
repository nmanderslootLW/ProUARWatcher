//go:build windows

package collector

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"
)

func TestResultsMirror(t *testing.T) {
	base, share := t.TempDir(), t.TempDir()
	out := filepath.Join(base, "data")
	os.MkdirAll(out, 0o755)
	os.WriteFile(filepath.Join(out, "arw-CONTOSO-CL01-a.jsonl"), []byte("{\"t\":\"header\"}\n"), 0o644)
	os.WriteFile(filepath.Join(out, "arw-CONTOSO-CL01-b.jsonl"), []byte("{\"t\":\"header\"}\n"), 0o644)
	os.WriteFile(filepath.Join(base, "install.log"), []byte("installed\n"), 0o644)
	r := newResultsSync(share, "CONTOSO-CL01", out, base, log.New(io.Discard, "", 0))
	if err := r.sync(Status{Host: "CONTOSO-CL01", Running: true, Starts: 3}); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(share, "CONTOSO-CL01")
	for _, f := range []string{"arw-CONTOSO-CL01-a.jsonl", "arw-CONTOSO-CL01-b.jsonl", "install.log", "status.json"} {
		if _, err := os.Stat(filepath.Join(dst, f)); err != nil {
			t.Fatalf("%s not mirrored: %v", f, err)
		}
	}
	var st Status
	b, _ := os.ReadFile(filepath.Join(dst, "status.json"))
	if json.Unmarshal(b, &st) != nil || st.Starts != 3 || !st.Running || st.Version == "" {
		t.Fatalf("status.json: %s", b)
	}
	os.Remove(filepath.Join(out, "arw-CONTOSO-CL01-a.jsonl")) // removed locally by the file cap
	if err := r.sync(Status{Host: "CONTOSO-CL01"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "arw-CONTOSO-CL01-a.jsonl")); !os.IsNotExist(err) {
		t.Fatal("file deleted locally is still on the share")
	}
	if m, _ := filepath.Glob(filepath.Join(dst, "*.tmp")); len(m) > 0 {
		t.Fatalf("temporary files left: %v", m)
	}
}
