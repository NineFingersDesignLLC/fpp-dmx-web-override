package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type channelMask [64]byte

func (m *channelMask) add(channel int) { m[(channel-1)/8] |= 1 << ((channel - 1) % 8) }
func (m channelMask) contains(channel int) bool {
	return m[(channel-1)/8]&(1<<((channel-1)%8)) != 0
}

func parseRanges(text string) (channelMask, error) {
	var allowed channelMask
	for _, row := range strings.Split(text, ",") {
		from, to, found := strings.Cut(strings.TrimSpace(row), "-")
		first, a := strconv.Atoi(strings.TrimSpace(from))
		last, b := strconv.Atoi(strings.TrimSpace(to))
		if !found || a != nil || b != nil || first < 1 || last > 512 || first > last {
			return channelMask{}, errors.New("Each range must be ordered and between channels 1 and 512")
		}
		for channel := first; channel <= last; channel++ {
			allowed.add(channel)
		}
	}
	return allowed, nil
}

type slotState struct {
	mask   channelMask
	values [512]byte
	count  int
}

func requestedSlots(state cloudState, now time.Time, armAfter int64, allowed channelMask) slotState {
	var slots slotState
	age := now.UnixMilli() - state.ReceivedAt
	if state.Mode != "viewer" || state.ReceivedAt <= armAfter || age < -500 || age > 1500 {
		return slots
	}
	apply := func(channel, value int) {
		if allowed.contains(channel) {
			slots.mask.add(channel)
			slots.values[channel-1] = byte(value)
			slots.count++
		}
	}
	if state.Channels != nil {
		for name, value := range state.Channels {
			channel, err := strconv.Atoi(name)
			if err != nil || channel < 1 || channel > 512 || strconv.Itoa(channel) != name ||
				value == nil || *value < 0 || *value > 255 {
				return slotState{}
			}
			apply(channel, *value)
		}
		return slots
	}
	value := requestedValue(state, now, armAfter)
	if value < 0 {
		return slots
	}
	colors := [...]int{0, 8, 14, 20, 26, 32, 38, 44, 50, 57}
	for offset, level := range [...]int{value >> 16 & 255, value >> 8 & 255, colors[value>>24], 5, value & 255, 0} {
		apply(154+offset, level)
	}
	return slots
}

func slotsMessage(key []byte, nonce string, seq uint64, slots slotState) string {
	if slots.count == 0 {
		return overrideMessage(key, nonce, seq, -1, false)
	}
	data := append(make([]byte, 0, 64+slots.count), slots.mask[:]...)
	for channel := 1; channel <= 512; channel++ {
		if slots.mask.contains(channel) {
			data = append(data, slots.values[channel-1])
		}
	}
	encoded := hex.EncodeToString(data)
	signed := fmt.Sprintf("DMX_SLOTS_V1 %s %d %s", nonce, seq, encoded)
	return fmt.Sprintf("DMX_SLOTS_V1 %d %s %s", seq, encoded, signature(key, signed))
}
