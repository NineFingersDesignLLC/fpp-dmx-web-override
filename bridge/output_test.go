package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSwitching(t *testing.T) {
	now := time.Now()
	var s source
	m, _ := parseRanges("154-159,512-512")
	a, b, c := 255, 0, 79
	q := &cue{requestedSlots(cloudState{"viewer", now.UnixMilli(), map[string]*int{"154": &a, "155": &b, "512": &c, "160": &a}}, now, 0, m), now.Add(1500 * time.Millisecond)}
	p := packet{size: 513, at: now}
	p.data[155] = 13
	p.data[160] = 91
	if o, _ := s.next(now, nil, nil, false); o.size != 0 {
		t.Fatal("idle")
	}
	if o, _ := s.next(now, &p, nil, false); o != p {
		t.Fatal("pass")
	}
	if o, _ := s.next(now, &p, q, false); o.data[154] != 255 || o.data[155] != 0 || o.data[160] != 91 || o.data[512] != 79 {
		t.Fatal("merge")
	}
	if o, _ := s.next(now.Add(249*time.Millisecond), nil, q, false); o.size != 0 {
		t.Fatal("premature fallback")
	}
	for i := 0; i < 10; i++ {
		o, _ := s.next(now.Add(inputTimeout+time.Duration(i)*standalonePeriod), nil, q, false)
		if o.size != 513 || o.data[0] != 0 || o.data[154] != 255 || o.data[160] != 0 || o.data[512] != 79 {
			t.Fatal("web only")
		}
	}
	p.at = now.Add(time.Second)
	if o, _ := s.next(p.at, &p, q, false); o.data[154] != 255 || o.data[160] != 91 {
		t.Fatal("restore")
	}
	if o, _ := s.next(p.at, &p, nil, false); o != p {
		t.Fatal("release")
	}
	if o, _ := s.next(p.at, &p, q, true); o.data[160] != 0 || o.data[154] != 255 {
		t.Fatal("ignore")
	}
	for i := 0; i < 4; i++ {
		o, _ := s.next(q.until, &p, q, true)
		if (o.size == 513) != (i < 3) || o.data != (frame{}) {
			t.Fatal("clear", i)
		}
	}
}
func TestShortPacket(t *testing.T) {
	var d decoder
	count := 0
	for _, b := range []byte{255, 0, 0, 0, 35, 149, 249, 255, 0, 0} {
		if d.feed(b) {
			count++
		}
	}
	if count != 1 || d.size != 4 || d.data[3] != 249 {
		t.Fatal(d)
	}
	now := time.Now()
	p := packet{d.data, d.size, now}
	var s source
	q := &cue{until: now.Add(time.Second)}
	q.slots.count = 1
	q.slots.mask.add(3)
	if o, _ := s.next(now, &p, q, false); o.size != 4 || o.data[3] != 0 {
		t.Fatal("short merge")
	}
	q.slots.mask.add(4)
	q.slots.count++
	if o, _ := s.next(now, &p, q, false); o != p {
		t.Fatal("partial override")
	}
}
func TestNoInputPort(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	os.WriteFile(path, []byte(`{"IgnoreInput":true,"Output":"/dev/ttyAMA2","Worker":"https://example.org","Ranges":"1-10"}`), 0600)
	if c, e := config(path); e != nil || !c.IgnoreInput {
		t.Fatal(e)
	}
}
