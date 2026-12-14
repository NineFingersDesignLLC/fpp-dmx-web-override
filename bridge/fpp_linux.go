package main

import (
	"context"
	"net/http"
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
