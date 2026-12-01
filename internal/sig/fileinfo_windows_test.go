//go:build windows

package sig

import (
	"os"
	"path/filepath"
	"testing"
)

// Reads only a system file; nothing is written.
func TestReadVersionSystemFile(t *testing.T) {
	p := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	v := ReadVersion(p)
	if v.Company == "" || v.FileVersion == "" {
		t.Fatalf("no version info from %s: %+v", p, v)
	}
}
