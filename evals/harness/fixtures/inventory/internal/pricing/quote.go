package pricing

import (
	"fmt"

	"example.com/inventory/internal/domain"
)

// Options tune a quote.
type Options struct {
	Wholesale bool
	Promo     string
}

// Quote is the priced result for one order line. All amounts are in cents.
type Quote struct {
	SKU      domain.SKU
	Qty      int
	Unit     domain.Money
	List     domain.Money // Unit * Qty
	Discount domain.Money // what the tier and the promo take off
	Net      domain.Money // List - Discount, the base for tax
}

// Price quotes qty units of p. The tier discount and the promo discount do not
// stack: the customer gets the larger one.
func Price(p domain.Product, qty int, opts Options) (Quote, error) {
	if qty <= 0 {
		return Quote{}, fmt.Errorf("%w: %d", domain.ErrInvalidQty, qty)
	}
	tiers := RetailTiers
	if opts.Wholesale {
		tiers = WholesaleTiers
	}
	bp := TierDiscount(tiers, qty)
	promo, err := PromoDiscount(opts.Promo)
	if err != nil {
		return Quote{}, err
	}
	if promo > bp {
		bp = promo
	}
	list := p.Unit.Times(qty)
	disc := list.Scale(bp)
	return Quote{SKU: p.SKU, Qty: qty, Unit: p.Unit, List: list, Discount: disc, Net: list - disc}, nil
}

// PriceOrder quotes every line of an order with the products found by lookup.
func PriceOrder(o domain.Order, lookup func(domain.SKU) (domain.Product, bool), promo string) ([]Quote, error) {
	out := make([]Quote, 0, len(o.Lines))
	for _, l := range o.Lines {
		p, ok := lookup(l.SKU)
		if !ok {
			return nil, fmt.Errorf("%w: %s", domain.ErrUnknownProduct, l.SKU)
		}
		q, err := Price(p, l.Qty, Options{Wholesale: o.Wholesale, Promo: promo})
		if err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, nil
}

// CacheKey identifies a quote request; the api package caches quotes under it.
func CacheKey(sku domain.SKU, qty int, region string) string {
	return fmt.Sprintf("quote:%s:%d:%s", sku, qty, region)
}
