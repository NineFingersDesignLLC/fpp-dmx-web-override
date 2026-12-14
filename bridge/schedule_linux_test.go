package main

import (
	"testing"
	"time"
)

func TestWeeklySchedule(t *testing.T) {
	zone, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	schedule := bridgeSchedule{Enabled: true, Days: make([]scheduleDay, 7)}
	schedule.Days[0] = scheduleDay{Enabled: true, Start: 1320, End: 60}
	for _, test := range []struct {
		utc  string
		want bool
	}{
		{"2026-12-15T03:59:00Z", false},
		{"2026-12-15T04:00:00Z", true},
		{"2026-12-15T06:59:00Z", true},
		{"2026-12-15T07:00:00Z", false},
		{"2026-12-16T04:00:00Z", false},
	} {
		now, err := time.Parse(time.RFC3339, test.utc)
		if err != nil {
			t.Fatal(err)
		}
		if got := schedule.active(now, zone); got != test.want {
			t.Errorf("%s: got %t, want %t", test.utc, got, test.want)
		}
	}
}
