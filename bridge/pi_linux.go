package main

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
)

type settings struct {
	IP, Worker, Key, Ranges string
	OverrideUntil           int64 `json:",omitempty"`
}

func main() {
	if err := runPi(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runPi() error {
	flags := flag.NewFlagSet("dmx-web-override-bridge", flag.ContinueOnError)
	fpp := flags.Bool("fpp", false, "follow scheduled playback on local Falcon Player")
	configPath := flags.String("config", "", "path to a private bridge settings file")
	if err := flags.Parse(os.Args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 1 || (flags.Arg(0) != "setup" && flags.Arg(0) != "run") {
		return errors.New("Usage: dmx-web-override-bridge [-config FILE] setup | run")
	}
	path := *configPath
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		path = filepath.Join(dir, "dmx-web-override", "bridge.json")
	}
	if flags.Arg(0) == "setup" {
		return setupPi(filepath.Dir(path), path)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if *fpp {
		runFPP(ctx, path)
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("run setup first: %w", err)
	}
	config, err := decodeSettings(data)
	if err != nil {
		return err
	}
	address, key, allowed, err := config.validate()
	if err != nil {
		return err
	}
	runScheduledBridge(ctx, address, key, allowed, cloudSchedule())
	return nil
}

func decodeSettings(data []byte) (settings, error) {
	var config settings
	if err := json.Unmarshal(data, &config); err != nil {
		return config, errors.New("Invalid bridge settings")
	}
	return config, nil
}

func (config settings) validate() (string, []byte, channelMask, error) {
	ip := net.ParseIP(config.IP)
	if ip == nil || ip.To4() == nil {
		return "", nil, channelMask{}, errors.New("Gateway IP must be IPv4")
	}
	endpoint, err := url.Parse(config.Worker)
	if err != nil || endpoint.Scheme != "https" || endpoint.Hostname() == "" || endpoint.User != nil {
		return "", nil, channelMask{}, errors.New("Enter the HTTPS Cloudflare Worker URL")
	}
	key, err := hex.DecodeString(config.Key)
	if err != nil || len(key) != 32 {
		return "", nil, channelMask{}, errors.New("The OTA key must contain 64 hex characters")
	}
	allowed, err := parseRanges(config.Ranges)
	if err != nil {
		return "", nil, channelMask{}, err
	}
	endpoint.Path, endpoint.RawPath, endpoint.RawQuery, endpoint.Fragment = "/api/spotlight", "", "", ""
	stateURL = endpoint.String()
	return net.JoinHostPort(ip.String(), "3232"), key, allowed, nil
}

func setupPi(dir, path string) error {
	terminal, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return errors.New("Open a terminal or SSH session to run setup")
	}
	defer terminal.Close()
	reader := bufio.NewScanner(terminal)
	prompt := func(label, fallback string) string {
		fmt.Fprintf(terminal, "%s [%s]: ", label, fallback)
		if !reader.Scan() {
			return ""
		}
		if text := strings.TrimSpace(reader.Text()); text != "" {
			return text
		}
		return fallback
	}
	config := settings{
		IP:     prompt("Gateway IP", ""),
		Worker: prompt("Worker URL", ""),
		Ranges: prompt("Allowed DMX ranges (example 154-160,172-180)", ""),
	}
	changeEcho := func(mode string) error {
		cmd := exec.Command("stty", mode)
		cmd.Stdin = terminal
		return cmd.Run()
	}
	if err := changeEcho("-echo"); err != nil {
		return errors.New("Could not hide key entry")
	}
	defer changeEcho("echo")
	fmt.Fprint(terminal, "Paste OTA key (hidden): ")
	if reader.Scan() {
		config.Key = strings.TrimSpace(reader.Text())
	}
	restoreErr := changeEcho("echo")
	fmt.Fprintln(terminal)
	if restoreErr != nil {
		return restoreErr
	}
	_, _, _, err = config.validate()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "bridge-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	writeErr := json.NewEncoder(file).Encode(config)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return err
	}
	fmt.Println("Bridge settings saved.")
	return nil
}
