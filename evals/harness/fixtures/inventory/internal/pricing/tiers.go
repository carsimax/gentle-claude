// Package pricing turns a product, a quantity and some options into a quote.
package pricing

// Tier gives a percentage discount from a minimum quantity, in basis points.
type Tier struct {
	MinQty   int
	Discount int64
}

// RetailTiers apply to ordinary customers.
var RetailTiers = []Tier{{10, 300}, {50, 700}, {200, 1000}}

// WholesaleTiers apply when the order is flagged wholesale.
var WholesaleTiers = []Tier{{1, 500}, {25, 1000}, {100, 1500}, {500, 2000}}

// TierDiscount returns the best discount whose MinQty is at most qty.
func TierDiscount(tiers []Tier, qty int) int64 {
	var best int64
	for _, t := range tiers {
		if qty >= t.MinQty && t.Discount > best {
			best = t.Discount
		}
	}
	return best
}
