package domain

import (
	"fmt"
	"regexp"
	"strings"
)

// SKU identifies a product: a category prefix of 3 to 5 capitals, a dash and four digits.
type SKU string

var skuPattern = regexp.MustCompile(`^[A-Z]{3,5}-\d{4}$`)

// ParseSKU trims and upper-cases s and checks its shape.
func ParseSKU(s string) (SKU, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if !skuPattern.MatchString(s) {
		return "", fmt.Errorf("%w: %q", ErrInvalidSKU, s)
	}
	return SKU(s), nil
}

// Category is the prefix before the dash.
func (s SKU) Category() string {
	cat, _, _ := strings.Cut(string(s), "-")
	return cat
}
