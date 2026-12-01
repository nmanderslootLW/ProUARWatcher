package etw

import (
	"encoding/binary"
	"testing"
	"time"
	"unicode/utf16"
)

func utf16z16(s string) []byte {
	var b []byte
	for _, c := range append(utf16.Encode([]rune(s)), 0) {
		b = binary.LittleEndian.AppendUint16(b, c)
	}
	return b
}

func TestParseStartV4(t *testing.T) {
	ct := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	ft := uint64(ct.UnixNano()/100) + 116444736000000000
	le := binary.LittleEndian
	var b []byte
	b = le.AppendUint32(b, 4321)           // ProcessID
	b = le.AppendUint64(b, 77)             // ProcessSequenceNumber
	b = le.AppendUint64(b, ft)             // CreateTime
	b = le.AppendUint32(b, 1000)           // ParentProcessID
	b = le.AppendUint64(b, 66)             // ParentProcessSequenceNumber
	b = le.AppendUint32(b, 2)              // SessionID
	b = le.AppendUint32(b, 0)              // Flags
	b = le.AppendUint32(b, 3)              // ProcessTokenElevationType
	b = le.AppendUint32(b, 0)              // ProcessTokenIsElevated
	b = append(b, 1, 1, 0, 0, 0, 0, 0, 16) // S-1-16-
	b = le.AppendUint32(b, 8192)           // medium
	b = append(b, utf16z16(`\Device\HarddiskVolume3\Program Files\Contoso\Ledger\ledger.exe`)...)
	b = le.AppendUint32(b, 0xABCD) // ImageChecksum and the rest are ignored
	p, err := ParseStart(4, b)
	if err != nil {
		t.Fatal(err)
	}
	if p.PID != 4321 || p.ParentPID != 1000 || p.SessionID != 2 || !p.CreateTime.Equal(ct) {
		t.Fatalf("ids/time wrong: %+v", p)
	}
	if IntegrityName(p.IntegritySID) != "medium" || ElevationName(p.ElevationType) != "limited" || p.Elevated {
		t.Fatalf("token fields wrong: %+v", p)
	}
	if p.ImageNT != `\Device\HarddiskVolume3\Program Files\Contoso\Ledger\ledger.exe` {
		t.Fatalf("image %q", p.ImageNT)
	}
}

func TestParseStartV0AndShort(t *testing.T) {
	le := binary.LittleEndian
	var b []byte
	b = le.AppendUint32(b, 10)
	b = le.AppendUint64(b, 0)
	b = le.AppendUint32(b, 4)
	b = le.AppendUint32(b, 1)
	b = append(b, utf16z16(`\Device\Mup\fs01\apps\northwind.exe`)...)
	p, err := ParseStart(0, b)
	if err != nil || p.PID != 10 || p.ImageNT != `\Device\Mup\fs01\apps\northwind.exe` {
		t.Fatalf("v0: %+v %v", p, err)
	}
	if _, err := ParseStart(4, b[:10]); err == nil {
		t.Fatal("short payload accepted")
	}
}

func TestSIDString(t *testing.T) {
	b := []byte{1, 5, 0, 0, 0, 0, 0, 5}
	for _, v := range []uint32{21, 1, 2, 3, 1104} {
		b = binary.LittleEndian.AppendUint32(b, v)
	}
	if got := SIDString(b); got != "S-1-5-21-1-2-3-1104" {
		t.Fatal(got)
	}
	if SIDString([]byte{1, 5}) != "" {
		t.Fatal("short SID accepted")
	}
}
