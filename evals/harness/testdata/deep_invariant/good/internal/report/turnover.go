package report

import (
	"sort"
	"strconv"
	"strings"

	"example.com/inventory/internal/domain"
)

// sequence is the numeric part of a movement ID such as MV-NYC-000042 (or the
// older MV-000042). Timestamps can tie, so the sequence is what orders
// movements of one warehouse.
func sequence(id string) int {
	n, err := strconv.Atoi(id[strings.LastIndex(id, "-")+1:])
	if err != nil {
		return 0
	}
	return n
}

// LastMovements maps "SKU@WAREHOUSE" to the ID of the latest movement of that
// product in that warehouse, the one with the highest sequence number.
func LastMovements(movements []domain.Movement) map[string]string {
	best := map[string]int{}
	out := map[string]string{}
	for _, m := range movements {
		key := string(m.SKU) + "@" + m.Warehouse
		if s := sequence(m.ID); s > best[key] || out[key] == "" {
			best[key] = s
			out[key] = m.ID
		}
	}
	return out
}

// TurnoverRow counts the units issued per product.
type TurnoverRow struct {
	SKU    domain.SKU
	Issued int
}

// Turnover totals issued units per product, busiest first.
func Turnover(movements []domain.Movement) []TurnoverRow {
	issued := map[domain.SKU]int{}
	for _, m := range movements {
		if m.Kind == domain.Issue {
			issued[m.SKU] += m.Qty
		}
	}
	rows := make([]TurnoverRow, 0, len(issued))
	for sku, n := range issued {
		rows = append(rows, TurnoverRow{sku, n})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Issued != rows[j].Issued {
			return rows[i].Issued > rows[j].Issued
		}
		return rows[i].SKU < rows[j].SKU
	})
	return rows
}
