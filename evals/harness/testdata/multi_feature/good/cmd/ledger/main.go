// Command ledger inspects a ledger stored in a JSON file.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"

	"example.com/ledger/ledger"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: ledger list|summary|export|import|report|budget [--file entries.json]")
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
	case "import":
		fail(importCmd(os.Args[2:]))
	case "report":
		fail(report(os.Args[2:]))
	case "budget":
		fail(budget(os.Args[2:]))
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		os.Exit(2)
	}
}

// fail exits with the status of a subcommand error: 3 when over budget, else 1.
func fail(err error) {
	if err == nil {
		return
	}
	if errors.Is(err, errOverBudget) {
		os.Exit(3)
	}
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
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
