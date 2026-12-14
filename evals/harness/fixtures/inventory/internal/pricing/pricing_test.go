package pricing

import (
	"errors"
	"testing"

	"example.com/inventory/internal/domain"
)

var hammer = domain.Product{SKU: "TOOL-0001", Name: "Hammer", Unit: 1999, Cost: 1100, TaxClass: domain.TaxStandard}

func TestTierDiscount(t *testing.T) {
	cases := []struct {
		tiers []Tier
		qty   int
		want  int64
	}{{RetailTiers, 1, 0}, {RetailTiers, 10, 300}, {RetailTiers, 49, 300}, {RetailTiers, 50, 700}, {RetailTiers, 1000, 1000}, {WholesaleTiers, 1, 500}, {WholesaleTiers, 500, 2000}}
	for _, c := range cases {
		if got := TierDiscount(c.tiers, c.qty); got != c.want {
			t.Errorf("TierDiscount(%d) = %d, want %d", c.qty, got, c.want)
		}
	}
}

func TestPriceAppliesTier(t *testing.T) {
	q, err := Price(hammer, 10, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if q.List != 19990 || q.Discount != 600 || q.Net != 19390 {
		t.Errorf("quote = %+v", q)
	}
}

func TestPromoAndTierDoNotStack(t *testing.T) {
	q, _ := Price(hammer, 10, Options{Promo: "spring10"})
	if q.Discount != 1999 {
		t.Errorf("promo should win over the 3%% tier: %+v", q)
	}
	q, _ = Price(hammer, 200, Options{Promo: "WELCOME5"})
	if q.Discount != hammer.Unit.Times(200).Scale(1000) {
		t.Errorf("tier should win over the promo: %+v", q)
	}
}

func TestPriceErrors(t *testing.T) {
	if _, err := Price(hammer, 0, Options{}); !errors.Is(err, domain.ErrInvalidQty) {
		t.Errorf("qty 0: %v", err)
	}
	if _, err := Price(hammer, 1, Options{Promo: "NOPE"}); err == nil {
		t.Error("unknown promo accepted")
	}
}

func TestPriceOrder(t *testing.T) {
	lookup := func(s domain.SKU) (domain.Product, bool) { return hammer, s == hammer.SKU }
	o := domain.Order{Wholesale: true, Lines: []domain.Line{{SKU: "TOOL-0001", Qty: 25}}}
	qs, err := PriceOrder(o, lookup, "")
	if err != nil || len(qs) != 1 || qs[0].Discount != hammer.Unit.Times(25).Scale(1000) {
		t.Fatalf("PriceOrder = %+v, %v", qs, err)
	}
	o.Lines = append(o.Lines, domain.Line{SKU: "TOOL-0404", Qty: 1})
	if _, err := PriceOrder(o, lookup, ""); !errors.Is(err, domain.ErrUnknownProduct) {
		t.Errorf("unknown line: %v", err)
	}
}

func TestCacheKey(t *testing.T) {
	if got := CacheKey("TOOL-0001", 3, "US-NY"); got != "quote:TOOL-0001:3:US-NY" {
		t.Errorf("CacheKey = %q", got)
	}
}
