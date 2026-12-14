package ledger

import (
	"strings"
	"testing"
)

func TestParseAmount(t *testing.T) {
	ok := map[string]int64{"12.50": 1250, "-0.05": -5, "0.00": 0, "1234.56": 123456}
	for in, want := range ok {
		got, err := ParseAmount(in)
		if err != nil || got != want {
			t.Errorf("ParseAmount(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"12.5", "12", "1x.00", "--1.00", "1.0a", ""} {
		if _, err := ParseAmount(in); err == nil {
			t.Errorf("ParseAmount(%q) succeeded, want error", in)
		}
	}
}

func TestImportCSV(t *testing.T) {
	good := "date,category,description,kind,amount\n2026-05-03,groceries,\"a, b\",debit,12.34\n"
	got, err := ImportCSV(strings.NewReader(good))
	if err != nil || len(got) != 1 || got[0].AmountCents != 1234 || got[0].Description != "a, b" {
		t.Fatalf("ImportCSV = %+v, %v", got, err)
	}
	bad := map[string]string{
		"date,category,description,kind,amount\n2026-05-03,x,y,transfer,1.00\n": `row 2: invalid kind "transfer" (want credit or debit)`,
		"date,category,description,kind,amount\n2026-02-30,x,y,debit,1.00\n":    `row 2: invalid date "2026-02-30" (want YYYY-MM-DD)`,
		"date,category,description,kind,amount\n2026-05-03,x,y,debit,1.0\n":     `row 2: invalid amount "1.0" (want a decimal with two places, like 12.50)`,
		"date,category,description,kind,amount\n2026-05-03,x,debit,1.00\n":      `row 2: expected 5 fields, got 4`,
		"a,b\n": `row 1: header must be date,category,description,kind,amount`,
	}
	for in, want := range bad {
		if _, err := ImportCSV(strings.NewReader(in)); err == nil || err.Error() != want {
			t.Errorf("ImportCSV(%q) error = %v, want %q", in, err, want)
		}
	}
}

func TestSpendByCategory(t *testing.T) {
	entries := []Entry{
		{Kind: "debit", AmountCents: 100, Category: "a", Date: "2026-03-01"},
		{Kind: "debit", AmountCents: 50, Date: "2026-03-09"},
		{Kind: "debit", AmountCents: 7, Category: "a", Date: "2026-04-01"},
		{Kind: "credit", AmountCents: 999, Category: "a", Date: "2026-03-01"},
		{Kind: "debit", AmountCents: 1, Category: "a"},
	}
	got := SpendByCategory(entries, "2026-03")
	if got["a"] != 100 || got[Uncategorized] != 50 || len(got) != 2 {
		t.Fatalf("SpendByCategory(2026-03) = %v", got)
	}
}

func TestOverBudget(t *testing.T) {
	entries := []Entry{
		{Kind: "debit", AmountCents: 100, Category: "a"},
		{Kind: "debit", AmountCents: 50, Category: "b"},
	}
	over := OverBudget(entries, map[string]int64{"a": 99, "b": 50, "c": 1})
	if len(over) != 1 || over[0].Category != "a" || over[0].Spent != 100 || over[0].Limit != 99 {
		t.Fatalf("OverBudget = %+v", over)
	}
}
