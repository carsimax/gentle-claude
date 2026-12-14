// Package report builds the figures managers read: valuation, low stock, turnover.
package report

import (
	"sort"

	"example.com/inventory/internal/domain"
)

// ValueRow is the stock value of one product across all warehouses.
type ValueRow struct {
	SKU    domain.SKU
	Name   string
	Qty    int
	AtCost domain.Money
	Retail domain.Money
}

// Valuation values the stock of every product that has any, sorted by SKU.
func Valuation(products []domain.Product, levels []domain.StockLevel) []ValueRow {
	qty := map[domain.SKU]int{}
	for _, l := range levels {
		qty[l.SKU] += l.Qty
	}
	var rows []ValueRow
	for _, p := range products {
		q := qty[p.SKU]
		if q == 0 {
			continue
		}
		rows = append(rows, ValueRow{SKU: p.SKU, Name: p.Name, Qty: q, AtCost: p.Cost.Times(q), Retail: p.Unit.Times(q)})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].SKU < rows[j].SKU })
	return rows
}

// TotalValue sums the cost and retail columns.
func TotalValue(rows []ValueRow) (cost, retail domain.Money) {
	for _, r := range rows {
		cost += r.AtCost
		retail += r.Retail
	}
	return cost, retail
}
