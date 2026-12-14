package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPorts(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings")
	for port, ok := range map[string]bool{"/dev/ttyAMA0": false, "/dev/ttyAMA2": true, "/tmp/x": false} {
		os.WriteFile(p, []byte(`{"Input":"/dev/ttyAMA0","Output":"`+port+`","Worker":"https://example.org","Ranges":"1-10"}`), 0600)
		if _, e := config(p); (e == nil) != ok {
			t.Fatal(port, e)
		}
	}
}
