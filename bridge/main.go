package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

type settings struct {
	Show, Device                  string
	Input, Output, Worker, Ranges string
	OverrideUntil                 int64
	IgnoreInput                   bool
}
type cloudState struct {
	Mode       string
	ReceivedAt int64
	Channels   map[string]*int
}
type cue struct {
	slots slotState
	until time.Time
}

var active atomic.Pointer[cue]
var portRE = regexp.MustCompile("^/dev/ttyAMA[0-9]{1,2}$")

func config(path string) (settings, error) {
	var c settings
	b, e := os.ReadFile(path)
	if e != nil {
		return c, e
	}
	if json.Unmarshal(b, &c) != nil || !portRE.MatchString(c.Output) || (!c.IgnoreInput && (!portRE.MatchString(c.Input) || c.Input == c.Output)) {
		return c, fmt.Errorf("select a Pi output UART and a separate input unless ignored")
	}
	u, e := url.Parse(c.Worker)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" {
		return c, fmt.Errorf("invalid Worker origin")
	}
	if c.Show != "" || c.Device != "" {
		if c.Worker != licensedOrigin || !showID.MatchString(c.Show) || !deviceKey.MatchString(c.Device) {
			return c, fmt.Errorf("check licensed show and pairing")
		}
	}
	_, e = parseRanges(c.Ranges)
	return c, e
}
func get(ctx context.Context, client *http.Client, endpoint string, result any, auth ...string) error {
	req, e := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if e != nil {
		return e
	}
	if len(auth) == 1 && auth[0] != "" {
		req.Header.Set("Authorization", "Bearer "+auth[0])
	}
	req.Header.Set("Cache-Control", "no-store")
	r, e := client.Do(req)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", r.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, 32769))
	if e != nil || len(b) > 32768 {
		return fmt.Errorf("response unavailable")
	}
	return json.Unmarshal(b, result)
}
func poll(ctx context.Context, c settings) {
	mask, _ := parseRanges(c.Ranges)
	armed := time.Now().UnixMilli()
	client := &http.Client{Timeout: 900 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	for ctx.Err() == nil {
		var s cloudState
		e := get(ctx, client, pollURL(c), &s, c.Device)
		delay := 500 * time.Millisecond
		if e == nil {
			webStatus("Connected · " + s.Mode)
			now := time.Now()
			slots := requestedSlots(s, now, armed, mask)
			if slots.count > 0 {
				active.Store(&cue{slots, now.Add(time.Duration(1500-(now.UnixMilli()-s.ReceivedAt)) * time.Millisecond)})
			} else {
				active.Store(nil)
			}
			if s.Mode == "viewer" {
				delay = 80 * time.Millisecond
			}
		} else {
			webStatus("Check service or license: " + e.Error())
			active.Store(nil)
			delay = time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}
func main() {
	path := flag.String("config", "bridge.json", "settings file")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	go monitor(ctx)
	var prev string
	for ctx.Err() == nil {
		c, e := config(*path)
		if e == nil {
			e = run(ctx, *path, c)
		}
		if e != nil {
			meter.Lock()
			meter.state.Error = e.Error()
			meter.Unlock()
		}
		if e != nil && e.Error() != prev {
			log.Print(e)
			prev = e.Error()
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

const licensedOrigin = "https://dmx-web-override-pi.jasonrapp7.workers.dev"

var showID = regexp.MustCompile("^[a-z0-9][a-z0-9-]{2,39}$")
var deviceKey = regexp.MustCompile("^[a-f0-9]{64}$")

func pollURL(c settings) string {
	if c.Show != "" {
		return licensedOrigin + "/s/" + c.Show + "/api/spotlight"
	}
	return strings.TrimRight(c.Worker, "/") + "/api/spotlight"
}
