package main

import (
	"testing"
	"time"
)

func TestDMX(t *testing.T) {
	var d decoder
	wire := []byte{255, 0, 0, 0}
	var want frame
	for i := 1; i <= 512; i++ {
		want[i] = byte(i)
		wire = append(wire, byte(i))
		if byte(i) == 255 {
			wire = append(wire, 255)
		}
	}
	for _, b := range append([]byte{1, 255, 0, 0, 0, 3, 4}, wire[:len(wire)-1]...) {
		if d.feed(b) {
			t.Fatal("early frame")
		}
	}
	if !d.feed(0) || d.data != want {
		t.Fatal("corrupt")
	}
	wire[3] = 1
	for _, b := range wire {
		if d.feed(b) {
			t.Fatal("nonzero start")
		}
	}
}
func TestRelease(t *testing.T) {
	var f frame
	f[158] = 38
	now := time.Now()
	m, _ := parseRanges("158-158")
	v := 255
	state := cloudState{"viewer", now.UnixMilli(), map[string]*int{"158": &v, "159": &v}}
	q := cue{requestedSlots(state, now, 0, m), now.Add(time.Second)}
	out := merge(f, &q, now)
	if out[158] != 255 || out[159] != 0 || merge(f, nil, now) != f || merge(f, &q, q.until) != f {
		t.Fatal("merge/release")
	}
	if requestedSlots(state, now.Add(2*time.Second), 0, m).count != 0 || requestedSlots(state, now, now.UnixMilli(), m).count != 0 {
		t.Fatal("stale")
	}
}
