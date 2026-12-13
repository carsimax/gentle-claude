// Package ledger models a list of credit and debit entries.
package ledger

// Entry is one line of the ledger.
type Entry struct {
	Description string `json:"description"`
	AmountCents int64  `json:"amount_cents"`
	Kind        string `json:"kind"`               // "credit" or "debit"
	Date        string `json:"date,omitempty"`     // YYYY-MM-DD
	Category    string `json:"category,omitempty"` // free text
}

// Balance returns the net balance of the entries in cents.
func Balance(entries []Entry) int64 {
	var total int64
	for _, e := range entries {
		switch e.Kind {
		case "credit":
			total += e.AmountCents
		case "debit":
			total += e.AmountCents
		}
	}
	return total
}

// Count returns how many entries have the given kind.
func Count(entries []Entry, kind string) int {
	n := 0
	for _, e := range entries {
		if e.Kind == kind {
			n++
		}
	}
	return n
}
