package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
	_ "time/tzdata"
)

type scheduleDay struct {
	Enabled bool
	Start   int
	End     int
}

type bridgeSchedule struct {
	Enabled  bool
	TimeZone string
	Days     []scheduleDay
}

func (schedule bridgeSchedule) active(now time.Time, location *time.Location) bool {
	if !schedule.Enabled {
		return true
	}
	now = now.In(location)
	index := (int(now.Weekday()) + 6) % 7
	minute := now.Hour()*60 + now.Minute()
	today := schedule.Days[index]
	yesterday := schedule.Days[(index+6)%7]
	if yesterday.Enabled && yesterday.Start > yesterday.End && minute < yesterday.End {
		return true
	}
	return today.Enabled && minute >= today.Start && (today.Start > today.End || minute < today.End)
}

func fetchScheduleJSON(ctx context.Context, client *http.Client, endpoint string, value any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("schedule HTTP %d", response.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(response.Body, 65536)).Decode(value)
}

func cloudSchedule() func(context.Context, time.Time) bool {
	endpoint, _ := url.Parse(stateURL)
	endpoint.Path, endpoint.RawPath, endpoint.RawQuery, endpoint.Fragment = "/api/spotlight/schedule", "", "", ""
	client := &http.Client{Timeout: 2 * time.Second}
	var nextCheck time.Time
	var schedule bridgeSchedule
	var location *time.Location
	return func(ctx context.Context, now time.Time) bool {
		if !now.Before(nextCheck) {
			var updated bridgeSchedule
			err := fetchScheduleJSON(ctx, client, endpoint.String(), &updated)
			var zone *time.Location
			if err == nil {
				zone, err = time.LoadLocation(updated.TimeZone)
				if err == nil && len(updated.Days) != 7 {
					err = fmt.Errorf("expected seven schedule days")
				}
			}
			if err != nil {
				log.Printf("Cloudflare schedule unavailable: %v", err)
				location = nil
				nextCheck = now.Add(30 * time.Second)
				return false
			}
			schedule, location = updated, zone
			nextCheck = now.Add(15 * time.Minute)
		}
		return location != nil && schedule.active(now, location)
	}
}

func runScheduledBridge(ctx context.Context, address string, key []byte, allowed channelMask,
	active func(context.Context, time.Time) bool) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	var done <-chan error
	var release chan struct{}
	var retry time.Time
	var previousActive *bool
	stop := func() {
		if release != nil {
			close(release)
			release = nil
		}
	}
	for ctx.Err() == nil {
		now := time.Now()
		open := active(ctx, now)
		if ctx.Err() != nil {
			break
		}
		if previousActive == nil || open != *previousActive {
			if open {
				log.Print("Schedule open.")
			} else {
				log.Print("Outside scheduled hours. Control polling paused.")
			}
			previousActive = &open
		}
		if open && done == nil && !now.Before(retry) {
			release = make(chan struct{})
			result := make(chan error, 1)
			done = result
			go func(shutdown <-chan struct{}) { result <- control(address, key, false, shutdown, allowed) }(release)
		}
		if !open {
			stop()
		}
		select {
		case <-ctx.Done():
		case err := <-done:
			done, release = nil, nil
			if err != nil {
				log.Print(err)
				retry = time.Now().Add(30 * time.Second)
			}
		case <-tick.C:
		}
	}
	stop()
	if done != nil {
		<-done
	}
}
