package report

import (
	"sort"

	"example.com/inventory/internal/domain"
	"example.com/inventory/internal/pricing"
)

// MarginRow is the margin of one product.
type MarginRow struct {
	SKU      domain.SKU
	Name     string
	MarginBP int64
}

// Margins lists every product with its margin, the thinnest first.
func Margins(products []domain.Product) []MarginRow {
	rows := make([]MarginRow, 0, len(products))
	for _, p := range products {
		rows = append(rows, MarginRow{p.SKU, p.Name, pricing.MarginBP(p)})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].MarginBP != rows[j].MarginBP {
			return rows[i].MarginBP < rows[j].MarginBP
		}
		return rows[i].SKU < rows[j].SKU
	})
	return rows
}
