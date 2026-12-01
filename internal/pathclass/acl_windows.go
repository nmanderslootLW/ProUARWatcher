//go:build windows

package pathclass

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	authz                               = windows.NewLazySystemDLL("authz.dll")
	procAuthzInitializeRM               = authz.NewProc("AuthzInitializeResourceManager")
	procAuthzInitializeContextFromSid   = authz.NewProc("AuthzInitializeContextFromSid")
	procAuthzAccessCheck                = authz.NewProc("AuthzAccessCheck")
	procAuthzFreeContext                = authz.NewProc("AuthzFreeContext")
	procAuthzInitializeContextFromToken = authz.NewProc("AuthzInitializeContextFromToken")
)

const (
	authzRMFlagNoAudit = 0x1
	fileWriteData      = 0x2 // FILE_WRITE_DATA on a file, FILE_ADD_FILE on a folder
)

type authzAccessRequest struct {
	DesiredAccess        uint32
	PrincipalSelfSid     uintptr
	ObjectTypeList       uintptr
	ObjectTypeListLength uint32
	OptionalArguments    uintptr
}

type authzAccessReply struct {
	ResultListLength      uint32
	GrantedAccessMask     *uint32
	SaclEvaluationResults *uint32
	Error                 *uint32
}

// Defaults returns the roots of this machine.
func Defaults() Roots {
	win := os.Getenv("SystemRoot")
	if win == "" {
		win = `C:\Windows`
	}
	var pf []string
	for _, v := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramW6432"} {
		if s := os.Getenv(v); s != "" {
			pf = append(pf, s)
		}
	}
	pd := os.Getenv("ProgramData")
	if pd == "" {
		pd = `C:\ProgramData`
	}
	sys := filepath.VolumeName(win) + `\`
	return Roots{Windir: win, ProgramFiles: pf, ProgramData: pd,
		FlexApp: []string{sys + "F", sys + "FADIA-T"}, SystemTemp: []string{filepath.Join(win, "Temp")}}
}

// Writable answers "may this user write here" with AuthzAccessCheck against the user's SID (groups resolved by
// Windows), independent of the process that started. Results are cached per (SID, path).
type Writable struct {
	mu     sync.Mutex
	rm     uintptr
	ctx    map[string]uintptr
	method map[string]string
	cache  map[string]bool
}

func NewWritable() (*Writable, error) {
	w := &Writable{ctx: map[string]uintptr{}, method: map[string]string{}, cache: map[string]bool{}}
	r, _, err := procAuthzInitializeRM.Call(authzRMFlagNoAudit, 0, 0, 0, 0, uintptr(unsafe.Pointer(&w.rm)))
	if r == 0 {
		return nil, fmt.Errorf("AuthzInitializeResourceManager: %w", err)
	}
	return w, nil
}

func (w *Writable) fromSid(sid string) (uintptr, error) {
	s, err := windows.StringToSid(sid)
	if err != nil {
		return 0, err
	}
	var ctx uintptr
	r, _, err := procAuthzInitializeContextFromSid.Call(0, uintptr(unsafe.Pointer(s)), w.rm, 0, 0, 0, uintptr(unsafe.Pointer(&ctx)))
	if r == 0 {
		return 0, fmt.Errorf("AuthzInitializeContextFromSid: %w", err)
	}
	return ctx, nil
}

// Prime makes sure there is a client context for sid, called as soon as a process of that user starts: from the SID
// (groups resolved by Windows; for a domain user that needs a domain controller), and when that fails from the token
// of process pid while it still runs. Returns the method used ("sid", "token") or an error.
func (w *Writable) Prime(sid string, pid uint32) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.ctx[sid]; ok {
		return w.method[sid], nil
	}
	ctx, serr := w.fromSid(sid)
	method := "sid"
	if serr != nil {
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if err != nil {
			return "", fmt.Errorf("%v; process token: %w", serr, err)
		}
		defer windows.CloseHandle(h)
		var tok windows.Token
		if err := windows.OpenProcessToken(h, windows.TOKEN_QUERY, &tok); err != nil {
			return "", fmt.Errorf("%v; process token: %w", serr, err)
		}
		defer tok.Close()
		if tok.IsElevated() {
			// An elevated token has Administrators enabled and would make every folder look writable. Not cached:
			// the next non-elevated process of this user primes the context.
			return "", fmt.Errorf("%v; process token is elevated, not used", serr)
		}
		r, _, err := procAuthzInitializeContextFromToken.Call(0, uintptr(tok), w.rm, 0, 0, 0, uintptr(unsafe.Pointer(&ctx)))
		if r == 0 {
			return "", fmt.Errorf("%v; AuthzInitializeContextFromToken: %w", serr, err)
		}
		method = "token"
	}
	w.ctx[sid], w.method[sid] = ctx, method
	return method, nil
}

// Method returns how the context of sid was made ("sid", "token" or "").
func (w *Writable) Method(sid string) string { w.mu.Lock(); defer w.mu.Unlock(); return w.method[sid] }

// Check reports whether sid has FILE_WRITE_DATA / FILE_ADD_FILE on path.
func (w *Writable) Check(sid, path string) (bool, error) {
	key := sid + "|" + norm(path)
	w.mu.Lock()
	defer w.mu.Unlock()
	if v, ok := w.cache[key]; ok {
		return v, nil
	}
	ctx, ok := w.ctx[sid]
	if !ok {
		var err error
		if ctx, err = w.fromSid(sid); err != nil {
			return false, err
		}
		w.ctx[sid] = ctx
		w.method[sid] = "sid"
	}
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.GROUP_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return false, err
	}
	var granted, errCode uint32
	req := authzAccessRequest{DesiredAccess: fileWriteData}
	reply := authzAccessReply{ResultListLength: 1, GrantedAccessMask: &granted, Error: &errCode}
	r, _, err := procAuthzAccessCheck.Call(0, ctx, uintptr(unsafe.Pointer(&req)), 0, uintptr(unsafe.Pointer(sd)), 0, 0, uintptr(unsafe.Pointer(&reply)), 0)
	if r == 0 {
		return false, fmt.Errorf("AuthzAccessCheck: %w", err)
	}
	v := errCode == 0 && granted&fileWriteData != 0
	w.cache[key] = v
	return v, nil
}

// Close frees the client contexts.
func (w *Writable) Close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, c := range w.ctx {
		procAuthzFreeContext.Call(c)
	}
	w.ctx = map[string]uintptr{}
}
