package pricing

import "example.com/inventory/internal/domain"

// MarginBP is the gross margin of a product in basis points of its unit price.
// A product with no unit price has a margin of zero.
func MarginBP(p domain.Product) int64 {
	if p.Unit <= 0 {
		return 0
	}
	return int64(p.Unit-p.Cost) * 10000 / int64(p.Unit)
}

// MarkupPrice returns cost plus a markup of bp basis points on cost, rounded to
// the nearest cent.
func MarkupPrice(cost domain.Money, bp int64) domain.Money {
	return cost + cost.Scale(bp)
}

// BelowMargin lists the products whose margin is under minBP.
func BelowMargin(products []domain.Product, minBP int64) []domain.SKU {
	var out []domain.SKU
	for _, p := range products {
		if MarginBP(p) < minBP {
			out = append(out, p.SKU)
		}
	}
	return out
}
