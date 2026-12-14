package main

import (
	"encoding/json"
	"flag"
	"os"
	"strings"

	"example.com/ledger/ledger"
)

// loadEntries parses the --file flag of a subcommand and reads the entries.
func loadEntries(name string, args []string) ([]ledger.Entry, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	file := fs.String("file", "entries.json", "path to the entries JSON file")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(*file)
	if err != nil {
		return nil, err
	}
	var entries []ledger.Entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	for i := range entries {
		entries[i].Kind = strings.ToLower(entries[i].Kind)
	}
	return entries, nil
}
