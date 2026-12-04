//go:build windows

package main

import (
	"testing"
	"time"
)

func TestParseSince(t *testing.T) {
	now := time.Date(2026, 12, 4, 15, 0, 0, 0, time.Local)
	for in, want := range map[string]time.Time{
		"14:30":                time.Date(2026, 12, 4, 14, 30, 0, 0, time.Local),
		"2026-12-03 08:15":     time.Date(2026, 12, 3, 8, 15, 0, 0, time.Local),
		"2026-12-03T08:15":     time.Date(2026, 12, 3, 8, 15, 0, 0, time.Local),
		"2026-12-03T08:15:00Z": time.Date(2026, 12, 3, 8, 15, 0, 0, time.UTC),
	} {
		got, err := parseSince(in, now)
		if err != nil || !got.Equal(want) {
			t.Errorf("%q: %v %v, want %v", in, got, err, want)
		}
	}
	if _, err := parseSince("yesterday", now); err == nil {
		t.Error("yesterday: no error")
	}
}
