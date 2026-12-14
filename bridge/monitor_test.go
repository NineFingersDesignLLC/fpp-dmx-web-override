package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestLive(t *testing.T) {
	now := time.Now()
	q := cue{until: now.Add(time.Second)}
	q.slots.mask.add(1)
	q.slots.mask.add(512)
	q.slots.values[511] = 255
	meter.state.Input[1] = 122
	meter.state.Output[1] = 0
	defer func() { meter.state = telemetry{} }()
	s := sample(now, &q)
	b, _ := json.Marshal(s)
	if !strings.Contains(string(b), `"Commands":{"1":0,"512":255}`) || !strings.Contains(string(b), `"Input":[0,122,`) || s.Output[1] != 0 {
		t.Fatal("channel indexing or zero command")
	}
	if len(sample(q.until, &q).Commands) != 0 || len(sample(now, nil).Commands) != 0 {
		t.Fatal("expired cue")
	}
}
