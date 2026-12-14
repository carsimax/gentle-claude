package pricing

import (
	"testing"

	"example.com/inventory/internal/domain"
)

func TestMarginBP(t *testing.T) {
	if got := MarginBP(domain.Product{Unit: 2000, Cost: 1500}); got != 2500 {
		t.Errorf("MarginBP = %d, want 2500", got)
	}
	if got := MarginBP(domain.Product{Unit: 0, Cost: 10}); got != 0 {
		t.Errorf("free product margin = %d", got)
	}
}

func TestMarkupPrice(t *testing.T) {
	if got := MarkupPrice(1999, 5000); got != 2999 {
		t.Errorf("MarkupPrice = %d, want 2999", got)
	}
}

func TestBelowMargin(t *testing.T) {
	ps := []domain.Product{{SKU: "A-0001", Unit: 100, Cost: 90}, {SKU: "B-0001", Unit: 100, Cost: 40}}
	got := BelowMargin(ps, 3000)
	if len(got) != 1 || got[0] != "A-0001" {
		t.Errorf("BelowMargin = %v", got)
	}
}
