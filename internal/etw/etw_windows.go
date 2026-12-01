//go:build windows

package etw

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// KernelProcess is the Microsoft-Windows-Kernel-Process provider.
var KernelProcess = windows.GUID{Data1: 0x22FB2CD6, Data2: 0x0E7B, Data3: 0x422B, Data4: [8]byte{0xA0, 0xC7, 0x2F, 0xAD, 0x1F, 0xD0, 0xE7, 0x16}}

const (
	keywordProcess          = 0x10 // WINEVENT_KEYWORD_PROCESS
	levelInformation        = 4
	wnodeFlagTracedGUID     = 0x00020000
	eventTraceRealTimeMode  = 0x00000100
	controlStop             = 1
	enableProvider          = 1
	enablePropertySID       = 0x1
	processTraceRealTime    = 0x00000100
	processTraceEventRecord = 0x10000000
	extTypeSID              = 0x0002
	errAlreadyExists        = syscall.Errno(183)
)

var (
	advapi32           = windows.NewLazySystemDLL("advapi32.dll")
	procStartTrace     = advapi32.NewProc("StartTraceW")
	procControlTrace   = advapi32.NewProc("ControlTraceW")
	procEnableTraceEx2 = advapi32.NewProc("EnableTraceEx2")
	procOpenTrace      = advapi32.NewProc("OpenTraceW")
	procProcessTrace   = advapi32.NewProc("ProcessTrace")
	procCloseTrace     = advapi32.NewProc("CloseTrace")
)

type wnodeHeader struct {
	BufferSize        uint32
	ProviderID        uint32
	HistoricalContext uint64
	TimeStamp         int64
	GUID              windows.GUID
	ClientContext     uint32
	Flags             uint32
}

// eventTraceProperties is EVENT_TRACE_PROPERTIES (120 bytes on amd64), followed in memory by the logger name.
type eventTraceProperties struct {
	Wnode               wnodeHeader
	BufferSize          uint32
	MinimumBuffers      uint32
	MaximumBuffers      uint32
	MaximumFileSize     uint32
	LogFileMode         uint32
	FlushTimer          uint32
	EnableFlags         uint32
	AgeLimit            int32
	NumberOfBuffers     uint32
	FreeBuffers         uint32
	EventsLost          uint32
	BuffersWritten      uint32
	LogBuffersLost      uint32
	RealTimeBuffersLost uint32
	LoggerThreadID      uintptr
	LogFileNameOffset   uint32
	LoggerNameOffset    uint32
}

// enableTraceParameters is ENABLE_TRACE_PARAMETERS (version 2).
type enableTraceParameters struct {
	Version          uint32
	EnableProperty   uint32
	ControlFlags     uint32
	SourceID         windows.GUID
	EnableFilterDesc uintptr
	FilterDescCount  uint32
}

// eventTraceLogfile is EVENT_TRACE_LOGFILEW (448 bytes on amd64); the parts the consumer never reads are byte arrays.
type eventTraceLogfile struct {
	LogFileName         *uint16
	LoggerName          *uint16
	CurrentTime         int64
	BuffersRead         uint32
	ProcessTraceMode    uint32
	CurrentEvent        [88]byte  // EVENT_TRACE
	LogfileHeader       [280]byte // TRACE_LOGFILE_HEADER
	BufferCallback      uintptr
	BufferSize          uint32
	Filled              uint32
	EventsLost          uint32
	_                   uint32
	EventRecordCallback uintptr
	IsKernelTrace       uint32
	_                   uint32
	Context             uintptr
}

type eventDescriptor struct {
	ID      uint16
	Version uint8
	Channel uint8
	Level   uint8
	Opcode  uint8
	Task    uint16
	Keyword uint64
}

type eventHeader struct {
	Size            uint16
	HeaderType      uint16
	Flags           uint16
	EventProperty   uint16
	ThreadID        uint32
	ProcessID       uint32
	TimeStamp       int64
	ProviderID      windows.GUID
	EventDescriptor eventDescriptor
	ProcessorTime   uint64
	ActivityID      windows.GUID
}

// eventRecord is EVENT_RECORD (112 bytes on amd64).
type eventRecord struct {
	Header            eventHeader
	BufferContext     uint32
	ExtendedDataCount uint16
	UserDataLength    uint16
	ExtendedData      *extendedDataItem
	UserData          *byte
	UserContext       uintptr
}

type extendedDataItem struct {
	Reserved1 uint16
	ExtType   uint16
	Reserved2 uint16
	DataSize  uint16
	DataPtr   *byte // ULONGLONG in the header; a pointer on amd64
}

// Event is what the consumer hands on: a process start (Start set) or stop (StopPID set).
type Event struct {
	Start    *ProcessStart
	UserSID  string
	StopPID  uint32
	ParseErr error
}

// Session is one real-time trace session with the Kernel-Process provider enabled.
type Session struct {
	name    string
	handle  uint64
	trace   uint64
	Dropped atomic.Uint64 // events not handed on because the channel was full
}

var (
	cbOnce    sync.Once
	cbPtr     uintptr
	cbTarget  atomic.Pointer[chan Event]
	cbSession atomic.Pointer[Session]
)

func callback(r *eventRecord) uintptr {
	ch := cbTarget.Load()
	if ch == nil || r.Header.ProviderID != KernelProcess {
		return 0
	}
	data := unsafe.Slice(r.UserData, int(r.UserDataLength))
	var ev Event
	switch r.Header.EventDescriptor.ID {
	case 1:
		p, err := ParseStart(r.Header.EventDescriptor.Version, data)
		ev.Start, ev.ParseErr = &p, err
		if r.ExtendedData != nil {
			for _, it := range unsafe.Slice(r.ExtendedData, int(r.ExtendedDataCount)) {
				if it.ExtType == extTypeSID && it.DataSize >= 8 && it.DataPtr != nil {
					ev.UserSID = SIDString(unsafe.Slice(it.DataPtr, int(it.DataSize)))
				}
			}
		}
	case 2:
		pid, err := ParseStopPID(data)
		ev.StopPID, ev.ParseErr = pid, err
	default:
		return 0
	}
	select {
	case *ch <- ev:
	default:
		if s := cbSession.Load(); s != nil {
			s.Dropped.Add(1)
		}
	}
	return 0
}

func newProps(name string) (*eventTraceProperties, []byte) {
	size := int(unsafe.Sizeof(eventTraceProperties{})) + (len(name)+1)*2
	buf := make([]byte, size)
	p := (*eventTraceProperties)(unsafe.Pointer(&buf[0]))
	p.Wnode.BufferSize = uint32(size)
	p.Wnode.Flags = wnodeFlagTracedGUID
	p.Wnode.ClientContext = 2 // system time
	p.LogFileMode = eventTraceRealTimeMode
	p.FlushTimer = 1
	p.LoggerNameOffset = uint32(unsafe.Sizeof(eventTraceProperties{}))
	return p, buf
}

// Start creates (or takes over a leftover of) the named session, enables Kernel-Process with the user SID attached,
// and opens it for real-time consumption. Events go to out; Run blocks while they are delivered. Needs admin.
func Start(name string, out chan Event) (*Session, error) {
	np, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	stop(name) // a session left behind by a crash keeps the name taken
	props, buf := newProps(name)
	var h uint64
	r, _, _ := procStartTrace.Call(uintptr(unsafe.Pointer(&h)), uintptr(unsafe.Pointer(np)), uintptr(unsafe.Pointer(props)))
	if r != 0 {
		return nil, fmt.Errorf("StartTrace: %w", syscall.Errno(r))
	}
	_ = buf
	s := &Session{name: name, handle: h}
	params := enableTraceParameters{Version: 2, EnableProperty: enablePropertySID}
	r, _, _ = procEnableTraceEx2.Call(uintptr(h), uintptr(unsafe.Pointer(&KernelProcess)), enableProvider, levelInformation,
		keywordProcess, 0, 0, uintptr(unsafe.Pointer(&params)))
	if r != 0 {
		stop(name)
		return nil, fmt.Errorf("EnableTraceEx2: %w", syscall.Errno(r))
	}
	cbOnce.Do(func() { cbPtr = syscall.NewCallback(callback) })
	cbTarget.Store(&out)
	cbSession.Store(s)
	lf := eventTraceLogfile{LoggerName: np, ProcessTraceMode: processTraceRealTime | processTraceEventRecord, EventRecordCallback: cbPtr}
	t, _, err := procOpenTrace.Call(uintptr(unsafe.Pointer(&lf)))
	if t == ^uintptr(0) || t == 0 {
		stop(name)
		return nil, fmt.Errorf("OpenTrace: %w", err)
	}
	s.trace = uint64(t)
	return s, nil
}

// Run delivers events until Close; it blocks.
func (s *Session) Run() error {
	r, _, _ := procProcessTrace.Call(uintptr(unsafe.Pointer(&s.trace)), 1, 0, 0)
	if r != 0 && syscall.Errno(r) != windows.ERROR_CANCELLED {
		return fmt.Errorf("ProcessTrace: %w", syscall.Errno(r))
	}
	return nil
}

// Close stops the session; Run returns.
func (s *Session) Close() error {
	cbTarget.Store(nil)
	err := stop(s.name)
	procCloseTrace.Call(uintptr(s.trace))
	return err
}

func stop(name string) error {
	np, _ := windows.UTF16PtrFromString(name)
	props, _ := newProps(name)
	r, _, _ := procControlTrace.Call(0, uintptr(unsafe.Pointer(np)), uintptr(unsafe.Pointer(props)), controlStop)
	if r != 0 && syscall.Errno(r) != windows.ERROR_WMI_INSTANCE_NOT_FOUND {
		return fmt.Errorf("ControlTrace stop: %w", syscall.Errno(r))
	}
	return nil
}

// ErrNotAdmin is returned by callers when StartTrace fails with access denied.
var ErrNotAdmin = errors.New("ETW session needs administrator rights")
