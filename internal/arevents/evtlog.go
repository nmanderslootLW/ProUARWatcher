//go:build windows

// Copied from SessionLab (backend/internal/evtlog, 2026-12-01).

// Package arevents reads ProfileUnity's Application Restriction events from the Application log through the Windows
// Event Log API (wevtapi.dll), without starting wevtutil.exe or PowerShell: a child process would itself be subject
// to Application Restrictions and show up in the very log being read.
//
// Event IDs (VERIFIED, 6.9.5.9783, source "Liquidware Application Restriction"): 5002 blocked (allow-list mode),
// 5003 blocked (deny-list mode), 5004 policy loaded.
package arevents

import (
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	wevtapi       = syscall.NewLazyDLL("wevtapi.dll")
	procEvtQuery  = wevtapi.NewProc("EvtQuery")
	procEvtNext   = wevtapi.NewProc("EvtNext")
	procEvtRender = wevtapi.NewProc("EvtRender")
	procEvtClose  = wevtapi.NewProc("EvtClose")
)

const (
	evtQueryChannelPath      = 0x1
	evtQueryForwardDirection = 0x100
	evtRenderEventXML        = 1
	errorNoMoreItems         = syscall.Errno(259)
	errorInsufficientBuffer  = syscall.Errno(122)
)

// Event is one rendered event.
type Event struct {
	Time     time.Time `json:"time"`
	ID       int       `json:"id"`
	Provider string    `json:"provider"`
	Data     []string  `json:"data"` // the EventData strings (the program path is among them)
}

type xmlEvent struct {
	System struct {
		Provider struct {
			Name string `xml:"Name,attr"`
		} `xml:"Provider"`
		EventID     int `xml:"EventID"`
		TimeCreated struct {
			SystemTime string `xml:"SystemTime,attr"`
		} `xml:"TimeCreated"`
	} `xml:"System"`
	EventData struct {
		Data []string `xml:"Data"`
	} `xml:"EventData"`
	UserData struct {
		Inner []byte `xml:",innerxml"`
	} `xml:"UserData"`
}

// Query returns the Application log events with these IDs from providers whose name contains providerPart,
// created at or after since, oldest first.
func Query(ids []int, providerPart string, since time.Time) ([]Event, error) {
	return QueryChannel("Application", ids, providerPart, since)
}

// QueryChannel is Query on another channel, e.g. "Microsoft-Windows-TerminalServices-LocalSessionManager/Operational"
// providerPart "" accepts every provider. Whether a
// standard user may read a given Operational channel depends on that channel's access rights (UNKNOWN per channel):
// a refusal comes back as an error.
func QueryChannel(channel string, ids []int, providerPart string, since time.Time) ([]Event, error) {
	xpath := xpathFor(ids, since)
	chp, _ := syscall.UTF16PtrFromString(channel)
	qp, _ := syscall.UTF16PtrFromString(xpath)
	h, _, err := procEvtQuery.Call(0, uintptr(unsafe.Pointer(chp)), uintptr(unsafe.Pointer(qp)), evtQueryChannelPath|evtQueryForwardDirection)
	if h == 0 {
		return nil, fmt.Errorf("EvtQuery: %w", err)
	}
	defer procEvtClose.Call(h)

	var out []Event
	handles := make([]uintptr, 16)
	for {
		var got uint32
		r, _, err := procEvtNext.Call(h, uintptr(len(handles)), uintptr(unsafe.Pointer(&handles[0])), 1000, 0, uintptr(unsafe.Pointer(&got)))
		if r == 0 {
			if errors.Is(err, errorNoMoreItems) {
				break
			}
			return out, fmt.Errorf("EvtNext: %w", err)
		}
		for _, ev := range handles[:got] {
			e, rerr := render(ev)
			procEvtClose.Call(ev)
			if rerr == nil && strings.Contains(strings.ToLower(e.Provider), strings.ToLower(providerPart)) {
				out = append(out, e)
			}
		}
	}
	return out, nil
}

// xpathFor selects the events with these IDs created at or after since.
func xpathFor(ids []int, since time.Time) string {
	var conds []string
	for _, id := range ids {
		conds = append(conds, fmt.Sprintf("EventID=%d", id))
	}
	return fmt.Sprintf("*[System[(%s) and TimeCreated[@SystemTime>='%s']]]",
		strings.Join(conds, " or "), since.UTC().Format("2006-01-02T15:04:05.000Z"))
}

func render(ev uintptr) (Event, error) {
	var used, props uint32
	r, _, err := procEvtRender.Call(0, ev, evtRenderEventXML, 0, 0, uintptr(unsafe.Pointer(&used)), uintptr(unsafe.Pointer(&props)))
	if r == 0 && !errors.Is(err, errorInsufficientBuffer) {
		return Event{}, fmt.Errorf("EvtRender: %w", err)
	}
	buf := make([]uint16, used/2+1)
	r, _, err = procEvtRender.Call(0, ev, evtRenderEventXML, uintptr(len(buf)*2), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&used)), uintptr(unsafe.Pointer(&props)))
	if r == 0 {
		return Event{}, fmt.Errorf("EvtRender: %w", err)
	}
	return parse(syscall.UTF16ToString(buf))
}

func parse(s string) (Event, error) {
	var x xmlEvent
	if err := xml.Unmarshal([]byte(s), &x); err != nil {
		return Event{}, err
	}
	t, _ := time.Parse(time.RFC3339Nano, x.System.TimeCreated.SystemTime)
	data := x.EventData.Data
	if len(data) == 0 && len(x.UserData.Inner) > 0 {
		data = []string{strings.TrimSpace(string(x.UserData.Inner))}
	}
	return Event{Time: t, ID: x.System.EventID, Provider: x.System.Provider.Name, Data: data}, nil
}
