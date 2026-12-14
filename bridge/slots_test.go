package main

import (
	"testing"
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
