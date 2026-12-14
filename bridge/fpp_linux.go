package main

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"os"
	"time"
)

func fppSchedule() func(context.Context, time.Time) bool {
	client := &http.Client{Timeout: time.Second}
	return func(ctx context.Context, _ time.Time) bool {
		var status struct {
			Scheduler struct {
				Status string
			}
		}
		err := fetchScheduleJSON(ctx, client, "http://127.0.0.1:32322/fppd/status", &status)
		return err == nil && status.Scheduler.Status == "playing"
	}
}

// FPP starts the service before a gateway is configured. The web form replaces
// the settings atomically. Release the previous connection before using new settings.
func runFPP(ctx context.Context, path string) {
	var lastError string
	for ctx.Err() == nil {
		data, err := os.ReadFile(path)
		if err == nil {
			err = runFPPConfig(ctx, path, data)
		}
		if err != nil && err.Error() != lastError {
			log.Printf("Waiting for bridge settings: %v", err)
			lastError = err.Error()
		} else if err == nil {
			lastError = ""
		}
		select {
		case <-ctx.Done():
		case <-time.After(time.Second):
		}
	}
}

func runFPPConfig(ctx context.Context, path string, data []byte) error {
	config, err := decodeSettings(data)
	if err != nil {
		return err
	}
	address, key, allowed, err := config.validate()
	if err != nil {
		return err
	}
	session, cancel := context.WithCancel(ctx)
	defer cancel()
	scheduled := fppSchedule()
	runScheduledBridge(session, address, key, allowed, func(ctx context.Context, now time.Time) bool {
		current, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(current, data) {
			cancel()
			return false
		}
		if now.Unix() < config.OverrideUntil {
			return true
		}
		return scheduled(ctx, now)
	})
	return nil
}
