//go:build windows

package etw

import (
	"testing"
	"unsafe"
)

// The Win32 structures are declared by hand; their sizes must match the SDK (amd64).
func TestLayout(t *testing.T) {
	for name, got := range map[string]uintptr{
		"EVENT_TRACE_PROPERTIES":          unsafe.Sizeof(eventTraceProperties{}),
		"EVENT_TRACE_LOGFILEW":            unsafe.Sizeof(eventTraceLogfile{}),
		"EVENT_RECORD":                    unsafe.Sizeof(eventRecord{}),
		"EVENT_HEADER":                    unsafe.Sizeof(eventHeader{}),
		"ENABLE_TRACE_PARAMETERS":         unsafe.Sizeof(enableTraceParameters{}),
		"EVENT_HEADER_EXTENDED_DATA_ITEM": unsafe.Sizeof(extendedDataItem{}),
	} {
		want := map[string]uintptr{"EVENT_TRACE_PROPERTIES": 120, "EVENT_TRACE_LOGFILEW": 448, "EVENT_RECORD": 112,
			"EVENT_HEADER": 80, "ENABLE_TRACE_PARAMETERS": 48, "EVENT_HEADER_EXTENDED_DATA_ITEM": 16}[name]
		if got != want {
			t.Errorf("%s: %d bytes, want %d", name, got, want)
		}
	}
	if off := unsafe.Offsetof(eventTraceLogfile{}.EventRecordCallback); off != 424 {
		t.Errorf("EventRecordCallback at %d, want 424", off)
	}
}
