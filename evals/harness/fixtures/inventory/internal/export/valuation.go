package export

import (
	"io"
	"strconv"

	"example.com/inventory/internal/report"
)

// Valuation writes the stock valuation as CSV: sku,name,qty,at_cost,retail.
func Valuation(w io.Writer, rows []report.ValueRow) error {
	out := make([][]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, []string{string(r.SKU), r.Name, strconv.Itoa(r.Qty), r.AtCost.String(), r.Retail.String()})
	}
	return writeRows(w, []string{"sku", "name", "qty", "at_cost", "retail"}, out)
}
