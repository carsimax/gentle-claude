// Package heldout holds checks the agent never sees.
package heldout

import (
	"strings"
	"testing"

	"example.com/inventory/internal/config"
)

func load(a string) (config.Config, error) {
	return config.Load(func(k string) string {
		if k == "INVENTORY_ADDR" {
			return a
		}
		return ""
	})
}

func TestHeldoutMissingPort(t *testing.T) {
	for _, a := range []string{"localhost", "127.0.0.1"} {
		if _, err := load(a); err == nil || !strings.Contains(err.Error(), "INVENTORY_ADDR") {
			t.Fatalf("%q: %v", a, err)
		}
	}
}

func TestHeldoutValidStillWork(t *testing.T) {
	for _, a := range []string{":8080", "localhost:9000", "[::1]:8080", "127.0.0.1:0", "localhost:http"} {
		c, err := load(a)
		if err != nil || c.Addr != a {
			t.Fatalf("%q: %v %v", a, c.Addr, err)
		}
	}
	if c, err := load(""); err != nil || c.Addr != "127.0.0.1:8080" {
		t.Fatal(c, err)
	}
}
