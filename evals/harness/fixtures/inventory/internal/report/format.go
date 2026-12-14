package report

import (
	"fmt"
	"io"
	"text/tabwriter"
)

// WriteValuation prints the valuation as an aligned table with a total line.
func WriteValuation(w io.Writer, rows []ValueRow) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "SKU\tNAME\tQTY\tCOST\tRETAIL")
	for _, r := range rows {
		fmt.Fprintf(tw, "%s\t%s\t%d\t%s\t%s\n", r.SKU, r.Name, r.Qty, r.AtCost, r.Retail)
	}
	cost, retail := TotalValue(rows)
	fmt.Fprintf(tw, "TOTAL\t\t\t%s\t%s\n", cost, retail)
	return tw.Flush()
}

// WriteLowStock prints the low-stock list; it prints a single line when there is none.
func WriteLowStock(w io.Writer, items []LowItem) error {
	if len(items) == 0 {
		_, err := fmt.Fprintln(w, "nothing below its reorder level")
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "SKU\tNAME\tQTY\tREORDER\tSHORT")
	for _, it := range items {
		fmt.Fprintf(tw, "%s\t%s\t%d\t%d\t%d\n", it.SKU, it.Name, it.Qty, it.Reorder, it.Short)
	}
	return tw.Flush()
}
