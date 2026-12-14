package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"
)

var stateURL string

type cloudState struct {
	Mode       string
	ReceivedAt int64
	Values     *struct{ Pan, Tilt, Dimmer, Color int }
	Channels   map[string]*int
}

func signature(key []byte, payload string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func fetch(client *http.Client) (cloudState, error) {
	var state cloudState
	req, err := http.NewRequest(http.MethodGet, stateURL, nil)
	if err != nil {
		return state, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	response, err := client.Do(req)
	if err != nil {
		return state, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return state, fmt.Errorf("Cloudflare HTTP %d", response.StatusCode)
	}
	err = json.NewDecoder(io.LimitReader(response.Body, 16384)).Decode(&state)
	if err == nil && state.Mode != "show" && state.Mode != "viewer" {
		err = errors.New("unexpected session mode")
	}
	return state, err
}

func requestedValue(state cloudState, now time.Time, armAfter int64) int {
	age := now.UnixMilli() - state.ReceivedAt
	v := state.Values
	if state.Mode != "viewer" || v == nil || state.ReceivedAt <= armAfter || age < -500 || age > 1500 ||
		v.Pan < 0 || v.Pan > 255 || v.Tilt < 0 || v.Tilt > 255 ||
		v.Dimmer < 0 || v.Dimmer > 255 || v.Color < 0 || v.Color > 9 {
		return -1
	}
	return v.Color<<24 | v.Pan<<16 | v.Tilt<<8 | v.Dimmer
}

func exchange(conn net.Conn, message string) ([]string, error) {
	conn.SetDeadline(time.Now().Add(300 * time.Millisecond))
	if _, err := io.WriteString(conn, message); err != nil {
		return nil, err
	}
	var data [512]byte
	n, err := conn.Read(data[:])
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(data[:n])), nil
}

func gatewayReply(conn net.Conn, message string) ([]string, error) {
	var err error
	for attempt := 0; attempt < 4; attempt++ {
		var reply []string
		reply, err = exchange(conn, message)
		if err == nil {
			return reply, nil
		}
	}
	return nil, err
}

func overrideMessage(key []byte, nonce string, sequence uint64, value int, legacy bool) string {
	command := "DMX_OVERRIDE_V1"
	var arguments string
	switch {
	case legacy:
		command = "RED1"
		arguments = fmt.Sprintf("%d %d", sequence, value)
	case value < 0:
		command = "DMX_RELEASE_V1"
		arguments = strconv.FormatUint(sequence, 10)
	default:
		arguments = fmt.Sprintf("%d %d", sequence, value)
	}
	return command + " " + arguments + " " + signature(key, command+" "+nonce+" "+arguments)
}

func control(address string, key []byte, statusOnly bool, shutdown <-chan struct{}, allowed ...channelMask) error {
	discoveryConn, err := net.Dial("udp", address)
	if err != nil {
		return err
	}
	discovery, err := gatewayReply(discoveryConn, "FOBBLE_DISCOVER_V1")
	discoveryConn.Close()
	if err != nil {
		return fmt.Errorf("No reply from ESP32 at %s. Check its power, Ethernet cable, and IP in Fobble Gateway Finder", address)
	}
	if len(discovery) != 3 || discovery[0] != "FOBBLE_GATEWAY_V1" {
		return errors.New("Unexpected reply from the gateway")
	}
	rangeMode := len(allowed) != 0
	if !rangeMode && !statusOnly && discovery[2] != "spot-live1" {
		return fmt.Errorf("Gateway reports firmware %s. This bridge expects spot-live1", discovery[2])
	}
	conn, err := net.Dial("udp", address)
	if err != nil {
		return err
	}
	defer conn.Close()
	helloCommand, ackCommand := "DMX_HELLO_V1", "DMX_ACK_V1"
	if rangeMode {
		helloCommand = "DMX_SLOTS_HELLO_V1"
	}
	hello, err := gatewayReply(conn, helloCommand)
	if rangeMode && err != nil {
		return errors.New("Gateway needs DMX Web Override v1.2 firmware for channel filtering")
	}
	legacy := err != nil
	if legacy {
		helloCommand, ackCommand = "RED_HELLO", "RED_ACK"
		hello, err = gatewayReply(conn, helloCommand)
	}
	if err != nil {
		return fmt.Errorf("ESP32 is reachable and reports %s, but did not answer the key handshake", discovery[2])
	}
	if len(hello) != 4 || hello[0] != helloCommand || len(hello[1]) != 32 {
		return errors.New("unexpected DMX gateway handshake")
	}
	nonce := hello[1]
	seq, err := strconv.ParseUint(hello[2], 10, 32)
	if err != nil {
		return err
	}
	send := func(value int, slots slotState) ([]string, error) {
		if seq == 4294967295 {
			return nil, errors.New("gateway sequence exhausted")
		}
		seq++
		message := overrideMessage(key, nonce, seq, value, legacy)
		if rangeMode {
			message = slotsMessage(key, nonce, seq, slots)
		}
		fields, err := exchange(conn, message)
		if err != nil {
			return nil, err
		}
		if len(fields) != 11 || fields[0] != ackCommand || fields[1] != nonce ||
			fields[2] != strconv.FormatUint(seq, 10) ||
			!hmac.Equal([]byte(fields[10]), []byte(signature(key, strings.Join(fields[:10], " ")))) {
			return nil, errors.New("missing or invalid signed acknowledgment")
		}
		return fields, nil
	}
	first, err := send(-1, slotState{})
	if err != nil {
		return fmt.Errorf("gateway authentication failed: %w", err)
	}
	if statusOnly {
		log.Printf("KEY VERIFIED. Gateway %s, F48 input=%s", hello[3], first[4])
		return nil
	}
	if rangeMode {
		log.Print("Bridge connected with channel filtering.")
	} else if legacy {
		log.Print("Bridge connected using legacy RED1 compatibility.")
	} else {
		log.Print("Bridge connected using DMX_OVERRIDE_V1 and DMX_RELEASE_V1.")
	}
	defer func() {
		if _, err := send(-1, slotState{}); err != nil {
			log.Printf("Release acknowledgment unavailable: %v", err)
		}
	}()
	started := time.Now()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	defer signal.Stop(stop)
	client := &http.Client{Timeout: 650 * time.Millisecond}
	var lastStatus string
	for {
		state, cloudErr := fetch(client)
		value := -1
		var slots slotState
		if cloudErr == nil {
			if rangeMode {
				slots = requestedSlots(state, time.Now(), started.UnixMilli(), allowed[0])
			} else {
				value = requestedValue(state, time.Now(), started.UnixMilli())
			}
		}
		ack, sendErr := send(value, slots)
		status := fmt.Sprintf("Cloud=%s value=%d cloud error=%v gateway error=%v",
			state.Mode, value, cloudErr, sendErr)
		if rangeMode {
			status = fmt.Sprintf("Cloud=%s override channels=%d cloud error=%v gateway error=%v", state.Mode, slots.count, cloudErr, sendErr)
		}
		if sendErr == nil {
			status += fmt.Sprintf(" F48 input=%s TX failures=%s OUT 154–159=%s",
				ack[4], ack[7], strings.TrimSuffix(ack[9], ",0"))
		}
		if status != lastStatus {
			log.Print(status)
			lastStatus = status
		}
		if sendErr != nil {
			return sendErr
		}
		select {
		case <-shutdown:
			return nil
		case <-stop:
			return nil
		case <-time.After(200 * time.Millisecond):
		}
	}
}
