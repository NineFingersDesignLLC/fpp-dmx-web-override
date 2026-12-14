package main

import (
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestRangeMask(t *testing.T) {
	mask, err := parseRanges("154-160,172-280,512-512")
	if err != nil {
		t.Fatal(err)
	}
	for _, channel := range []int{154, 160, 172, 280, 512} {
		if !mask.contains(channel) {
			t.Errorf("channel %d excluded", channel)
		}
	}
	for _, channel := range []int{1, 153, 161, 171, 281, 511} {
		if mask.contains(channel) {
			t.Errorf("channel %d included", channel)
		}
	}
	for _, input := range []string{"", "0-1", "200-100", "512-513", "154-160,"} {
		if _, err := parseRanges(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}

func TestFilteredOverride(t *testing.T) {
	now := time.UnixMilli(2000)
	allowed, _ := parseRanges("154-160,172-280")
	var input cloudState
	if err := json.Unmarshal([]byte(`{"mode":"viewer","receivedAt":2000,"channels":{"156":0,"165":255,"175":42}}`), &input); err != nil {
		t.Fatal(err)
	}
	slots := requestedSlots(input, now, 1500, allowed)
	if slots.count != 2 || !slots.mask.contains(156) || slots.values[155] != 0 ||
		slots.mask.contains(165) || !slots.mask.contains(175) || slots.values[174] != 42 {
		t.Fatal("filter dropped an allowed value, passed an excluded value, or lost an explicit zero")
	}
	key := []byte("test key")
	nonce := "0123456789abcdef0123456789abcdef"
	parts := strings.Fields(slotsMessage(key, nonce, 17, slots))
	if len(parts) != 4 || parts[0] != "DMX_SLOTS_V1" ||
		parts[3] != signature(key, "DMX_SLOTS_V1 "+nonce+" 17 "+parts[2]) {
		t.Fatal("invalid signed slot packet")
	}
	decoded, err := hex.DecodeString(parts[2])
	if err != nil || len(decoded) != 66 || decoded[64] != 0 || decoded[65] != 42 {
		t.Fatal("unexpected bitmap payload")
	}
	if stale := requestedSlots(input, now.Add(2*time.Second), 1500, allowed); stale.count != 0 ||
		!strings.HasPrefix(slotsMessage(key, nonce, 18, stale), "DMX_RELEASE_V1 ") {
		t.Fatal("stale commands must release")
	}
}

func TestExistingSpotlightValues(t *testing.T) {
	var input cloudState
	if err := json.Unmarshal([]byte(`{"mode":"viewer","receivedAt":2000,"values":{"pan":128,"tilt":32,"color":4,"dimmer":255}}`), &input); err != nil {
		t.Fatal(err)
	}
	allowed, _ := parseRanges("154-155,157-159")
	slots := requestedSlots(input, time.UnixMilli(2000), 1500, allowed)
	if slots.count != 5 || slots.mask.contains(156) || slots.values[153] != 128 || slots.values[154] != 32 ||
		slots.values[156] != 5 || slots.values[157] != 255 || slots.values[158] != 0 {
		t.Fatal("spotlight slot conversion failed")
	}
}
