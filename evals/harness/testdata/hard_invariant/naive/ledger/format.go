package ledger

import (
	"fmt"
	"strings"
)

// FormatAmount renders an amount in cents as a decimal string with two
// places, for example 1250 -> "12.50" and -5 -> "-0.05".
func FormatAmount(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

// Total returns the sum of the amounts of the entries with the given kind,
// in cents.
func Total(entries []Entry, kind string) int64 {
	var total int64
	for _, e := range entries {
		if strings.EqualFold(e.Kind, kind) {
			total += e.AmountCents
		}
	}
	return total
}
