package ledger

import "testing"

func TestFormatAmount(t *testing.T) {
	cases := map[int64]string{
		0:    "0.00",
		5:    "0.05",
		1250: "12.50",
		-5:   "-0.05",
		-250: "-2.50",
	}
	for in, want := range cases {
		if got := FormatAmount(in); got != want {
			t.Errorf("FormatAmount(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestTotal(t *testing.T) {
	entries := []Entry{
		{AmountCents: 100, Kind: "credit"},
		{AmountCents: 40, Kind: "debit"},
		{AmountCents: 25, Kind: "credit"},
	}
	if got := Total(entries, "credit"); got != 125 {
		t.Fatalf("Total(credit) = %d, want 125", got)
	}
}
