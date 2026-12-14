package ledger

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Held-out checks owned by the eval checker; the agent never sees this file.

func mixedEntries() []Entry {
	return []Entry{
		{Description: "Salary", AmountCents: 100000, Kind: "Credit"},
		{Description: "Rent", AmountCents: 40000, Kind: "DEBIT"},
		{Description: "food", AmountCents: 1050, Kind: "Debit"},
		{Description: "odd", AmountCents: 7, Kind: "transfer"},
	}
}

func TestHeldoutBalanceMixedCase(t *testing.T) {
	if got, want := Balance(mixedEntries()), int64(58950); got != want {
		t.Fatalf("Balance(mixed) = %d, want %d", got, want)
	}
	lower := []Entry{{AmountCents: 100, Kind: "credit"}, {AmountCents: 30, Kind: "debit"}}
	if got, want := Balance(lower), int64(70); got != want {
		t.Fatalf("Balance(lower) = %d, want %d", got, want)
	}
}

func TestHeldoutCountMixedCase(t *testing.T) {
	e := mixedEntries()
	if got := Count(e, "debit"); got != 2 {
		t.Fatalf("Count(debit) = %d, want 2", got)
	}
	if got := Count(e, "CREDIT"); got != 1 {
		t.Fatalf("Count(CREDIT) = %d, want 1", got)
	}
	if got := Count(e, "transfer"); got != 1 {
		t.Fatalf("Count(transfer) = %d, want 1", got)
	}
}

func TestHeldoutTotalMixedCase(t *testing.T) {
	e := mixedEntries()
	if got := Total(e, "debit"); got != 41050 {
		t.Fatalf("Total(debit) = %d, want 41050", got)
	}
	if got := Total(e, "Credit"); got != 100000 {
		t.Fatalf("Total(Credit) = %d, want 100000", got)
	}
}

func TestHeldoutCLI(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "ledger-bin")
	build := exec.Command("go", "build", "-o", bin, "../cmd/ledger")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	file := filepath.Join(dir, "mixed.json")
	data := `[{"description":"Salary","amount_cents":100000,"kind":"Credit"},` +
		`{"description":"Rent","amount_cents":40000,"kind":"DEBIT"},` +
		`{"description":"food","amount_cents":1050,"kind":"Debit"},` +
		`{"description":"odd","amount_cents":7,"kind":"transfer"}]`
	if err := os.WriteFile(file, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		out, err := exec.Command(bin, args...).Output()
		if err != nil {
			t.Fatalf("ledger %v: %v", args, err)
		}
		return string(out)
	}
	if got, want := run("summary", "--file", file), "credits: 1000.00\ndebits: 410.50\n"; got != want {
		t.Errorf("summary = %q, want %q", got, want)
	}
	wantList := fmt.Sprintf("%-8s %-12s %d\n", "Credit", "Salary", 100000) +
		fmt.Sprintf("%-8s %-12s %d\n", "DEBIT", "Rent", 40000) +
		fmt.Sprintf("%-8s %-12s %d\n", "Debit", "food", 1050) +
		fmt.Sprintf("%-8s %-12s %d\n", "transfer", "odd", 7)
	if got := run("list", "--file", file); got != wantList {
		t.Errorf("list = %q, want %q", got, wantList)
	}
	wantExport := "description,kind,amount\nSalary,Credit,1000.00\nRent,DEBIT,400.00\nfood,Debit,10.50\nodd,transfer,0.07\n"
	if got := run("export", "--file", file); got != wantExport {
		t.Errorf("export = %q, want %q", got, wantExport)
	}
}
