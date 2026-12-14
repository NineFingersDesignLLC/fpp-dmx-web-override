package main

import (
	"context"
	"log"
	"net/http"
	"time"
)

func gate(ctx context.Context, c settings) {
	client := &http.Client{Timeout: 600 * time.Millisecond}
	defer client.CloseIdleConnections()
	var cancel context.CancelFunc
	var done chan struct{}
	release := func() {
		if cancel != nil {
			cancel()
			<-done
			cancel = nil
		}
		active.Store(nil)
		webStatus("Off · schedule gate closed")
	}
	defer release()
	for ctx.Err() == nil {
		var status struct{ Scheduler struct{ Status string } }
		enabled := time.Now().Unix() < c.OverrideUntil || (get(ctx, client, "http://127.0.0.1:32322/fppd/status", &status) == nil && status.Scheduler.Status == "playing")
		if enabled && cancel == nil {
			session, stop := context.WithCancel(ctx)
			cancel = stop
			done = make(chan struct{})
			go func() { defer close(done); poll(session, c) }()
			log.Print("Web controls enabled")
		} else if !enabled && cancel != nil {
			release()
			log.Print("Show pass-through only")
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}
