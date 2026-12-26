// Package config reads the service settings from environment variables.
package config

import (
	"fmt"
	"net"
	"strconv"
)

// Config holds the settings of the service.
type Config struct {
	Addr      string // INVENTORY_ADDR, default 127.0.0.1:8080
	DataFile  string // INVENTORY_DATA, empty means the built-in seed only
	CacheSize int    // INVENTORY_CACHE_SIZE, default 256
}

// Load reads settings through getenv (os.Getenv in production).
func Load(getenv func(string) string) (Config, error) {
	c := Config{Addr: "127.0.0.1:8080", DataFile: getenv("INVENTORY_DATA"), CacheSize: 256}
	if v := getenv("INVENTORY_ADDR"); v != "" {
		_, port, err := net.SplitHostPort(v)
		if _, convErr := strconv.Atoi(port); err != nil || convErr != nil {
			return Config{}, fmt.Errorf("config: INVENTORY_ADDR must be host:port, got %q", v)
		}
		c.Addr = v
	}
	if v := getenv("INVENTORY_CACHE_SIZE"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return Config{}, fmt.Errorf("config: INVENTORY_CACHE_SIZE must be a positive integer, got %q", v)
		}
		c.CacheSize = n
	}
	return c, nil
}
