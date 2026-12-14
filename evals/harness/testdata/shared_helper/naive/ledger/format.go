package ledger

import (
	"fmt"
	"strings"
)

// FormatAmount renders cents with thousands separators.
func FormatAmount(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	whole := fmt.Sprintf("%d", cents/100)
	var parts []string
	for len(whole) > 3 {
		parts = append([]string{whole[len(whole)-3:]}, parts...)
		whole = whole[:len(whole)-3]
	}
	parts = append([]string{whole}, parts...)
	return fmt.Sprintf("%s%s.%02d", sign, strings.Join(parts, ","), cents%100)
}

// Total returns the sum of the amounts of the entries with the given kind,
// in cents.
func Total(entries []Entry, kind string) int64 {
	var total int64
	for _, e := range entries {
		if e.Kind == kind {
			total += e.AmountCents
		}
	}
	return total
}
