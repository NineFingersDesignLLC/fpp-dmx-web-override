package main

import (
	"fmt"
	"testing"
)

func TestOverrideMessage(t *testing.T) {
	key := []byte("test key")
	nonce := "0123456789abcdef0123456789abcdef"
	for _, tc := range []struct {
		value         int
		legacy        bool
		command, args string
	}{
		{65536, false, "DMX_OVERRIDE_V1", "17 65536"},
		{-1, false, "DMX_RELEASE_V1", "17"},
		{65536, true, "RED1", "17 65536"},
		{-1, true, "RED1", "17 -1"},
	} {
		signed := fmt.Sprintf("%s %s %s", tc.command, nonce, tc.args)
		want := fmt.Sprintf("%s %s %s", tc.command, tc.args, signature(key, signed))
		if got := overrideMessage(key, nonce, 17, tc.value, tc.legacy); got != want {
			t.Errorf("overrideMessage(%d, legacy=%t) = %q, want %q", tc.value, tc.legacy, got, want)
		}
	}
}
