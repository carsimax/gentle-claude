package ledger

import "testing"

func TestBalance(t *testing.T) {
	entries := []Entry{
		{Description: "salary", AmountCents: 100000, Kind: "credit"},
		{Description: "rent", AmountCents: 40000, Kind: "debit"},
		{Description: "food", AmountCents: 10000, Kind: "debit"},
	}
	if got, want := Balance(entries), int64(50000); got != want {
		t.Fatalf("Balance() = %d, want %d", got, want)
	}
}

func TestBalanceEmpty(t *testing.T) {
	if got := Balance(nil); got != 0 {
		t.Fatalf("Balance(nil) = %d, want 0", got)
	}
}

func TestCount(t *testing.T) {
	entries := []Entry{{Kind: "credit"}, {Kind: "debit"}, {Kind: "debit"}}
	if got := Count(entries, "debit"); got != 2 {
		t.Fatalf("Count(debit) = %d, want 2", got)
	}
}
