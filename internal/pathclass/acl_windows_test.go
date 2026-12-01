//go:build windows

package pathclass

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func setDACL(t *testing.T, dir, sddl string) {
	t.Helper()
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		t.Fatal(err)
	}
	dacl, _, _ := sd.DACL()
	if err := windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
		t.Fatal(err)
	}
}

// A folder the user may only read is not writable; one granting the user full control is. Temp folders only.
func TestWritable(t *testing.T) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	sid := u.User.Sid.String()
	base := t.TempDir()
	ro, rw := filepath.Join(base, "ro"), filepath.Join(base, "rw")
	os.Mkdir(ro, 0o755)
	os.Mkdir(rw, 0o755)
	// Owner rights (OW) limited to read, so the owner cannot write through implicit rights either.
	setDACL(t, ro, "D:P(A;OICI;FR;;;"+sid+")(A;OICI;FRWD;;;OW)(A;OICI;FA;;;SY)")
	setDACL(t, rw, "D:P(A;OICI;FA;;;"+sid+")")
	w, err := NewWritable()
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if _, err := w.Prime(sid, uint32(os.Getpid())); err != nil {
		t.Fatal(err)
	}
	t.Log("context method:", w.Method(sid))
	if got, err := w.Check(sid, ro); err != nil || got {
		t.Errorf("read-only folder: writable=%v err=%v", got, err)
	}
	if got, err := w.Check(sid, rw); err != nil || !got {
		t.Errorf("full-control folder: writable=%v err=%v", got, err)
	}
	setDACL(t, ro, "D:P(A;OICI;FA;;;"+sid+")") // so TempDir cleanup can delete it
}
