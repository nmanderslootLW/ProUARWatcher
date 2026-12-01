//go:build windows

// Package proctrack keeps the image path per running process (for the parent of a new start), maps NT device paths to
// DOS paths, and reads per-process and per-user facts the collector records.
package proctrack

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"sync"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Tracker maps a PID to its image path (DOS form).
type Tracker struct {
	mu  sync.Mutex
	img map[uint32]string
}

// NewTracker seeds the map with the processes running now.
func NewTracker() *Tracker {
	t := &Tracker{img: map[uint32]string{}}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return t
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		p := ImageOfPID(e.ProcessID)
		if p == "" {
			p = windows.UTF16ToString(e.ExeFile[:])
		}
		t.img[e.ProcessID] = p
	}
	return t
}

func (t *Tracker) Set(pid uint32, img string) { t.mu.Lock(); t.img[pid] = img; t.mu.Unlock() }
func (t *Tracker) Remove(pid uint32)          { t.mu.Lock(); delete(t.img, pid); t.mu.Unlock() }
func (t *Tracker) Get(pid uint32) string      { t.mu.Lock(); defer t.mu.Unlock(); return t.img[pid] }

// ImageOfPID returns the full image path of a running process, or "".
func ImageOfPID(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

var (
	ntdll                         = windows.NewLazySystemDLL("ntdll.dll")
	procNtQueryInformationProcess = ntdll.NewProc("NtQueryInformationProcess")
)

const processCommandLineInformation = 60

// CmdlineHash returns "sha256:<hex>" of the process's command line (UTF-8), or "" when it cannot be read (exited,
// protected). The command line itself is never kept.
func CmdlineHash(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]byte, 8192)
	for i := 0; i < 3; i++ {
		var ret uint32
		st, _, _ := procNtQueryInformationProcess.Call(uintptr(h), processCommandLineInformation,
			uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&ret)))
		if st == 0 {
			us := (*windows.NTUnicodeString)(unsafe.Pointer(&buf[0]))
			if us.Buffer == nil || us.Length == 0 {
				return ""
			}
			u := unsafe.Slice(us.Buffer, int(us.Length)/2)
			sum := sha256.Sum256([]byte(string(utf16.Decode(u))))
			clear(u)
			clear(buf)
			return "sha256:" + hex.EncodeToString(sum[:])
		}
		if ret <= uint32(len(buf)) {
			return ""
		}
		buf = make([]byte, ret)
	}
	return ""
}

// DosMapper turns \Device\HarddiskVolumeN\... into C:\... and \Device\Mup\server\share\... into \\server\share\....
type DosMapper struct {
	mu sync.Mutex
	m  map[string]string // device -> "C:"
}

func NewDosMapper() *DosMapper { d := &DosMapper{}; d.refresh(); return d }

func (d *DosMapper) refresh() {
	m := map[string]string{}
	buf := make([]uint16, 1024)
	for c := 'A'; c <= 'Z'; c++ {
		drive := string(c) + ":"
		dp, _ := windows.UTF16PtrFromString(drive)
		if n, err := windows.QueryDosDevice(dp, &buf[0], uint32(len(buf))); err == nil && n > 0 {
			m[strings.ToLower(windows.UTF16ToString(buf))] = drive
		}
	}
	d.mu.Lock()
	d.m = m
	d.mu.Unlock()
}

// ToDos maps an NT path; it returns the input unchanged when no device matches.
func (d *DosMapper) ToDos(nt string) string {
	low := strings.ToLower(nt)
	if strings.HasPrefix(low, `\device\mup\`) {
		return `\\` + nt[len(`\Device\Mup\`):]
	}
	if strings.HasPrefix(low, `\??\`) {
		return nt[4:]
	}
	for try := 0; try < 2; try++ {
		d.mu.Lock()
		for dev, drive := range d.m {
			if strings.HasPrefix(low, dev+`\`) {
				d.mu.Unlock()
				return drive + nt[len(dev):]
			}
		}
		d.mu.Unlock()
		if try == 0 {
			d.refresh() // a volume mounted after start
		}
	}
	return nt
}

// Users caches account names and profile paths per SID.
type Users struct {
	mu      sync.Mutex
	name    map[string]string
	profile map[string]string
}

func NewUsers() *Users { return &Users{name: map[string]string{}, profile: map[string]string{}} }

// Name returns DOMAIN\user for a SID, or "".
func (u *Users) Name(sid string) string {
	u.mu.Lock()
	defer u.mu.Unlock()
	if n, ok := u.name[sid]; ok {
		return n
	}
	n := ""
	if s, err := windows.StringToSid(sid); err == nil {
		if acc, dom, _, err := s.LookupAccount(""); err == nil {
			n = acc
			if dom != "" {
				n = dom + `\` + acc
			}
		}
	}
	u.name[sid] = n
	return n
}

// Profile returns the profile folder of a SID from the ProfileList key, or "".
func (u *Users) Profile(sid string) string {
	u.mu.Lock()
	defer u.mu.Unlock()
	if p, ok := u.profile[sid]; ok {
		return p
	}
	p := ""
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList\`+sid, registry.QUERY_VALUE); err == nil {
		if v, _, err := k.GetStringValue("ProfileImagePath"); err == nil {
			p, _ = registry.ExpandString(v)
		}
		k.Close()
	}
	if p != "" { // only cache hits: a profile is created at first logon
		u.profile[sid] = p
	}
	return p
}
