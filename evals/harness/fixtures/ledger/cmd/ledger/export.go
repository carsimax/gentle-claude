package main

import (
	"encoding/csv"
	"os"

	"example.com/ledger/ledger"
)

// export writes the entries as CSV: description, kind and amount.
func export(args []string) error {
	entries, err := loadEntries("export", args)
	if err != nil {
		return err
	}
	w := csv.NewWriter(os.Stdout)
	if err := w.Write([]string{"description", "kind", "amount"}); err != nil {
		return err
	}
	for _, e := range entries {
		if err := w.Write([]string{e.Description, e.Kind, ledger.FormatAmount(e.AmountCents)}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
