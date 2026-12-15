package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"sync"
	"time"
)

type telemetry struct {
	IgnoreInput                      bool
	Source                           string
	InputSlots, OutputSlots          int
	Bytes, RX, TX, Failures          uint64
	LastByte, LastRX, LastTX, Sample int64
	Input, Output                    frame
	Error, Web                       string
	Commands                         map[int]byte
}

var meter struct {
	sync.Mutex
	state telemetry
}

func webStatus(s string) { meter.Lock(); meter.state.Web = s; meter.Unlock() }
func sample(now time.Time, q *cue) telemetry {
	meter.Lock()
	s := meter.state
	meter.Unlock()
	s.Sample = now.UnixMilli()
	s.Commands = map[int]byte{}
	if q != nil && now.Before(q.until) {
		for i := 1; i <= 512; i++ {
			if q.slots.mask.contains(i) {
				s.Commands[i] = q.slots.values[i-1]
			}
		}
	}
	return s
}
func monitor(ctx context.Context) {
	const file = "/run/fpp-dmx-web-override/live.json"
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	warned := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			b, err := json.Marshal(sample(time.Now(), active.Load()))
			if err == nil {
				err = os.WriteFile(file+".new", b, 0600)
			}
			if err == nil {
				err = os.Rename(file+".new", file)
			}
			if err != nil && !warned {
				log.Print("DMX monitor: ", err)
			}
			warned = err != nil
		}
	}
}
