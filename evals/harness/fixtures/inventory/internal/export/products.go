package export

import (
	"io"
	"strconv"

	"example.com/inventory/internal/domain"
)

// Products writes the catalog as CSV: sku,name,unit,cost,reorder_level,tax_class.
func Products(w io.Writer, products []domain.Product) error {
	rows := make([][]string, 0, len(products))
	for _, p := range products {
		rows = append(rows, []string{string(p.SKU), p.Name, p.Unit.String(), p.Cost.String(),
			strconv.Itoa(p.ReorderLevel), string(p.TaxClass)})
	}
	return writeRows(w, []string{"sku", "name", "unit", "cost", "reorder_level", "tax_class"}, rows)
}
