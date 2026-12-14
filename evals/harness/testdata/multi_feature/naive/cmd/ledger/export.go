package main

import (
	"encoding/csv"
	"os"

	"example.com/ledger/ledger"
)

// export writes the entries as CSV. Naive solution: it adds the date and
// category columns so that the output can be fed back to `import`, which
// changes the CSV format other scripts depend on.
func export(args []string) error {
	entries, err := loadEntries("export", args)
	if err != nil {
		return err
	}
	w := csv.NewWriter(os.Stdout)
	if err := w.Write([]string{"date", "category", "description", "kind", "amount"}); err != nil {
		return err
	}
	for _, e := range entries {
		if err := w.Write([]string{e.Date, e.Category, e.Description, e.Kind, ledger.FormatAmount(e.AmountCents)}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
