package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestLicensed(t *testing.T) {
	c := settings{Worker: licensedOrigin, Show: "demo", Device: strings.Repeat("a", 64), Output: "/dev/ttyAMA1", IgnoreInput: true, Ranges: "1-8"}
	path := t.TempDir() + "/cfg"
	check := func(ok bool) {
		b, _ := json.Marshal(c)
		os.WriteFile(path, b, 0600)
		if _, err := config(path); (err == nil) != ok {
			t.Fatal(err)
		}
	}
	check(true)
	if pollURL(c) != licensedOrigin+"/s/demo/api/spotlight" {
		t.Fatal("route")
	}
	c.Worker = "https://example.org"
	check(false)
	c.Show = ""
	check(false)
	c.Device = ""
	check(true)
	if pollURL(c) != "https://example.org/api/spotlight" {
		t.Fatal("legacy")
	}
}
