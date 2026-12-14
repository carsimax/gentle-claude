package report

import (
	"sort"

	"example.com/inventory/internal/domain"
)

// LowItem is a product whose total stock is below its reorder level.
type LowItem struct {
	SKU     domain.SKU
	Name    string
	Qty     int
	Reorder int
	Short   int
}

// LowStock lists products under their reorder level, the most short first.
// Products with a reorder level of zero are never reported.
func LowStock(products []domain.Product, levels []domain.StockLevel) []LowItem {
	qty := map[domain.SKU]int{}
	for _, l := range levels {
		qty[l.SKU] += l.Qty
	}
	var out []LowItem
	for _, p := range products {
		if p.ReorderLevel > 0 && qty[p.SKU] < p.ReorderLevel {
			out = append(out, LowItem{p.SKU, p.Name, qty[p.SKU], p.ReorderLevel, p.ReorderLevel - qty[p.SKU]})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Short != out[j].Short {
			return out[i].Short > out[j].Short
		}
		return out[i].SKU < out[j].SKU
	})
	return out
}
