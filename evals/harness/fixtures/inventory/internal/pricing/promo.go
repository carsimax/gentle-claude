package pricing

import (
	"fmt"
	"strings"
)

// promos maps a promo code to a discount in basis points.
var promos = map[string]int64{
	"SPRING10":  1000,
	"WELCOME5":  500,
	"CLEARANCE": 2500,
}

// PromoDiscount looks a promo code up, ignoring case and surrounding spaces.
func PromoDiscount(code string) (int64, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return 0, nil
	}
	bp, ok := promos[code]
	if !ok {
		return 0, fmt.Errorf("pricing: unknown promo code %q", code)
	}
	return bp, nil
}
