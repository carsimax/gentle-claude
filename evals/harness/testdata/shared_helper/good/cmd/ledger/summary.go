package main

import (
	"fmt"

	"example.com/ledger/ledger"
)

// summary prints the total of the credits and of the debits.
func summary(args []string) error {
	entries, err := loadEntries("summary", args)
	if err != nil {
		return err
	}
	fmt.Printf("credits: %s\n", ledger.FormatAmountGrouped(ledger.Total(entries, "credit")))
	fmt.Printf("debits: %s\n", ledger.FormatAmountGrouped(ledger.Total(entries, "debit")))
	return nil
}
