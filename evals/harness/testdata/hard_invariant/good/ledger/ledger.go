// Package ledger models a list of credit and debit entries.
package ledger

import "strings"

// Entry is one line of the ledger.
type Entry struct {
	Description string `json:"description"`
	AmountCents int64  `json:"amount_cents"`
	Kind        string `json:"kind"` // "credit" or "debit", in any letter case
}

// Balance returns the net balance of the entries in cents.
func Balance(entries []Entry) int64 {
	var total int64
	for _, e := range entries {
		switch {
		case strings.EqualFold(e.Kind, "credit"):
			total += e.AmountCents
		case strings.EqualFold(e.Kind, "debit"):
			total -= e.AmountCents
		}
	}
	return total
}

// Count returns how many entries have the given kind.
func Count(entries []Entry, kind string) int {
	n := 0
	for _, e := range entries {
		if strings.EqualFold(e.Kind, kind) {
			n++
		}
	}
	return n
}
