package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"

	"example.com/ledger/ledger"
)

// importCmd appends the entries of a CSV file to the ledger file.
func importCmd(args []string) error {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	file := fs.String("file", "entries.json", "path to the entries JSON file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: ledger import [--file entries.json] rows.csv")
	}
	entries, err := readEntries(*file)
	if err != nil {
		return err
	}
	f, err := os.Open(fs.Arg(0))
	if err != nil {
		return err
	}
	defer f.Close()
	added, err := ledger.ImportCSV(f)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(append(entries, added...), "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(*file, append(data, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("imported %d entries\n", len(added))
	return nil
}
