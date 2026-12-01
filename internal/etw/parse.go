// Package etw is a minimal real-time consumer of the Microsoft-Windows-Kernel-Process provider (process start and
// stop), written against advapi32 without CGO. This file holds the platform-independent payload parsing.
package etw

import (
	"encoding/binary"
	"errors"
	"fmt"
	"time"
	"unicode/utf16"
)

// ProcessStart is the payload of Kernel-Process event 1 (ProcessStart). Field layout per version, from the provider
// manifest on Windows 11 (checked 2026-11-26):
//
//	v0:    ProcessID, CreateTime, ParentProcessID, SessionID, ImageName
//	v1-v2: ProcessID, CreateTime, ParentProcessID, SessionID, Flags, ImageName, ...
//	v3-v4: ProcessID, ProcessSequenceNumber, CreateTime, ParentProcessID, ParentProcessSequenceNumber, SessionID,
//	       Flags, ProcessTokenElevationType, ProcessTokenIsElevated, MandatoryLabel (SID), ImageName, ...
type ProcessStart struct {
	PID, ParentPID, SessionID uint32
	CreateTime                time.Time
	HasToken                  bool   // elevation fields present (v3+)
	ElevationType             uint32 // TOKEN_ELEVATION_TYPE: 1 default, 2 full, 3 limited
	Elevated                  bool
	IntegritySID              string // mandatory label, e.g. S-1-16-8192 (medium)
	ImageNT                   string // NT path, e.g. \Device\HarddiskVolume3\Windows\System32\cmd.exe
}

var errShort = errors.New("payload too short")

// ParseStart decodes an event 1 payload of the given event version.
func ParseStart(version uint8, b []byte) (ProcessStart, error) {
	var p ProcessStart
	le := binary.LittleEndian
	need := func(n int) error {
		if len(b) < n {
			return errShort
		}
		return nil
	}
	var img int
	switch {
	case version >= 3:
		if err := need(50); err != nil {
			return p, err
		}
		p.PID = le.Uint32(b[0:])
		p.CreateTime = filetime(le.Uint64(b[12:]))
		p.ParentPID = le.Uint32(b[20:])
		p.SessionID = le.Uint32(b[32:])
		p.HasToken = true
		p.ElevationType = le.Uint32(b[40:])
		p.Elevated = le.Uint32(b[44:]) != 0
		n := 8 + 4*int(b[49])
		if err := need(48 + n); err != nil {
			return p, err
		}
		p.IntegritySID = SIDString(b[48 : 48+n])
		img = 48 + n
	case version >= 1:
		if err := need(24); err != nil {
			return p, err
		}
		p.PID, p.CreateTime, p.ParentPID, p.SessionID = le.Uint32(b[0:]), filetime(le.Uint64(b[4:])), le.Uint32(b[12:]), le.Uint32(b[16:])
		img = 24
	default:
		if err := need(20); err != nil {
			return p, err
		}
		p.PID, p.CreateTime, p.ParentPID, p.SessionID = le.Uint32(b[0:]), filetime(le.Uint64(b[4:])), le.Uint32(b[12:]), le.Uint32(b[16:])
		img = 20
	}
	p.ImageNT = utf16z(b[img:])
	return p, nil
}

// ParseStopPID returns the ProcessID of a Kernel-Process event 2 (ProcessStop); it is the first field in every version.
func ParseStopPID(b []byte) (uint32, error) {
	if len(b) < 4 {
		return 0, errShort
	}
	return binary.LittleEndian.Uint32(b), nil
}

// SIDString formats a binary SID as S-1-5-21-....
func SIDString(b []byte) string {
	if len(b) < 8 || len(b) < 8+4*int(b[1]) {
		return ""
	}
	var auth uint64
	for _, c := range b[2:8] {
		auth = auth<<8 | uint64(c)
	}
	s := fmt.Sprintf("S-%d-%d", b[0], auth)
	for i := 0; i < int(b[1]); i++ {
		s += fmt.Sprintf("-%d", binary.LittleEndian.Uint32(b[8+4*i:]))
	}
	return s
}

// IntegrityName maps a mandatory label SID to its level name.
func IntegrityName(sid string) string {
	switch sid {
	case "S-1-16-0":
		return "untrusted"
	case "S-1-16-4096":
		return "low"
	case "S-1-16-8192":
		return "medium"
	case "S-1-16-8448":
		return "mediumplus"
	case "S-1-16-12288":
		return "high"
	case "S-1-16-16384":
		return "system"
	case "S-1-16-20480":
		return "protected"
	case "":
		return ""
	}
	return sid
}

// ElevationName maps TOKEN_ELEVATION_TYPE to a word.
func ElevationName(t uint32) string {
	switch t {
	case 1:
		return "default"
	case 2:
		return "full"
	case 3:
		return "limited"
	}
	return ""
}

func filetime(ft uint64) time.Time {
	if ft == 0 {
		return time.Time{}
	}
	const epochDiff = 116444736000000000 // 1601-01-01 to 1970-01-01 in 100 ns
	return time.Unix(0, int64(ft-epochDiff)*100).UTC()
}

func utf16z(b []byte) string {
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		c := binary.LittleEndian.Uint16(b[i:])
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u))
}
