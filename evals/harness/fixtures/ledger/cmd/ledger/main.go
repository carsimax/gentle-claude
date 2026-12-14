// Command ledger inspects a ledger stored in a JSON file.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"example.com/ledger/ledger"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: ledger list|summary|export [--file entries.json]")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "list":
		if err := list(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "summary":
		if err := summary(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "export":
		if err := export(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		os.Exit(2)
	}
}

func list(args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	file := fs.String("file", "entries.json", "path to the entries JSON file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	data, err := os.ReadFile(*file)
	if err != nil {
		return err
	}
	var entries []ledger.Entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return err
	}
	for _, e := range entries {
		fmt.Printf("%-8s %-12s %d\n", e.Kind, e.Description, e.AmountCents)
	}
	return nil
}
