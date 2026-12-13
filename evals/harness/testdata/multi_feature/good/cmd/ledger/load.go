package main

import (
	"encoding/json"
	"flag"
	"os"

	"example.com/ledger/ledger"
)

// readEntries reads the entries JSON file at path.
func readEntries(path string) ([]ledger.Entry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var entries []ledger.Entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

// loadEntries parses the --file flag of a subcommand and reads the entries.
func loadEntries(name string, args []string) ([]ledger.Entry, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	file := fs.String("file", "entries.json", "path to the entries JSON file")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	return readEntries(*file)
}
