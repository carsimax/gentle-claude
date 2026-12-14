// Command inventory is the stock and pricing service: a CLI, or an HTTP server with `serve`.
package main

import (
	"fmt"
	"net/http"
	"os"

	"example.com/inventory/internal/api"
	"example.com/inventory/internal/audit"
	"example.com/inventory/internal/cli"
	"example.com/inventory/internal/config"
	"example.com/inventory/internal/seed"
	"example.com/inventory/internal/store"
)

func main() {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	s := store.NewMemory()
	if cfg.DataFile != "" {
		err = s.LoadFile(cfg.DataFile)
	} else {
		err = seed.Populate(s)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		fmt.Fprintln(os.Stderr, "listening on", cfg.Addr)
		if err := http.ListenAndServe(cfg.Addr, api.New(s, audit.New(os.Stderr), cfg.CacheSize)); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, s))
}
