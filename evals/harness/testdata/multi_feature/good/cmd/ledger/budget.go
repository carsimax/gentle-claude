package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"

	"example.com/ledger/ledger"
)

// errOverBudget makes main exit with status 3 without printing an error.
var errOverBudget = errors.New("over budget")

// budget flags the categories whose debits exceed the limits in a JSON file.
func budget(args []string) error {
	fs := flag.NewFlagSet("budget", flag.ContinueOnError)
	file := fs.String("file", "entries.json", "path to the entries JSON file")
	limitsFile := fs.String("limits", "", "JSON object of category limits in cents")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *limitsFile == "" {
		return errors.New("--limits is required")
	}
	data, err := os.ReadFile(*limitsFile)
	if err != nil {
		return err
	}
	limits := map[string]int64{}
	if err := json.Unmarshal(data, &limits); err != nil {
		return err
	}
	entries, err := readEntries(*file)
	if err != nil {
		return err
	}
	over := ledger.OverBudget(entries, limits)
	if len(over) == 0 {
		fmt.Println("all categories within budget")
		return nil
	}
	for _, o := range over {
		fmt.Printf("over budget: %s spent %s of %s (over by %s)\n", o.Category,
			ledger.FormatAmount(o.Spent), ledger.FormatAmount(o.Limit), ledger.FormatAmount(o.Spent-o.Limit))
	}
	return errOverBudget
}
