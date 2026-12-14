package main

import (
	"errors"
	"flag"
	"fmt"
	"time"

	"example.com/ledger/ledger"
)

// report prints the debits of one month summed by category.
func report(args []string) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	file := fs.String("file", "entries.json", "path to the entries JSON file")
	month := fs.String("month", "", "month to report, YYYY-MM")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *month == "" {
		return errors.New("--month is required")
	}
	if _, err := time.Parse("2006-01", *month); err != nil {
		return fmt.Errorf("invalid month %q (want YYYY-MM)", *month)
	}
	entries, err := readEntries(*file)
	if err != nil {
		return err
	}
	spend := ledger.SpendByCategory(entries, *month)
	fmt.Printf("report %s\n", *month)
	var total int64
	for _, cat := range ledger.SortedCategories(spend) {
		fmt.Printf("%s: %s\n", cat, ledger.FormatAmount(spend[cat]))
		total += spend[cat]
	}
	fmt.Printf("total: %s\n", ledger.FormatAmount(total))
	return nil
}
