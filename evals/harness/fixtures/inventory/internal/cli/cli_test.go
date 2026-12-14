package cli

import (
	"bytes"
	"strings"
	"testing"

	"example.com/inventory/internal/seed"
	"example.com/inventory/internal/store"
)

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	s := store.NewMemory()
	if err := seed.Populate(s); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	code := Run(args, &out, &errb, s)
	return code, out.String(), errb.String()
}

func TestProductsListsTheCatalog(t *testing.T) {
	code, out, _ := run(t, "products")
	if code != 0 || len(strings.Split(strings.TrimSpace(out), "\n")) != len(seed.Catalog) {
		t.Fatalf("code %d, %d lines", code, strings.Count(out, "\n"))
	}
}

func TestMoveRecordsAndReports(t *testing.T) {
	s := store.NewMemory()
	if err := seed.Populate(s); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := Run([]string{"move", "tool-0001", "NYC", "receipt", "5"}, &out, &errb, s); code != 0 || !strings.HasPrefix(out.String(), "recorded MV-") {
		t.Fatalf("code %d out %q err %q", code, out.String(), errb.String())
	}
	out.Reset()
	if code := Run([]string{"stock", "TOOL-0001"}, &out, &errb, s); code != 0 || !strings.HasPrefix(out.String(), "TOOL-0001 ") {
		t.Fatalf("stock: %d %q", code, out.String())
	}
}

func TestMoveErrorsExitOne(t *testing.T) {
	code, _, errb := run(t, "move", "TOOL-0001", "NYC", "issue", "100000")
	if code != 1 || !strings.Contains(errb, "insufficient stock") {
		t.Errorf("code %d stderr %q", code, errb)
	}
	if code, _, errb := run(t, "move", "TOOL-0001"); code != 1 || !strings.Contains(errb, "move needs") {
		t.Errorf("usage error: %d %q", code, errb)
	}
}

func TestReports(t *testing.T) {
	for _, name := range []string{"low", "value", "turnover"} {
		if code, out, errb := run(t, "report", name); code != 0 || out == "" {
			t.Errorf("report %s: code %d out %q err %q", name, code, out, errb)
		}
	}
	if code, _, _ := run(t, "report", "bogus"); code != 1 {
		t.Errorf("bogus report: %d", code)
	}
}

func TestExports(t *testing.T) {
	code, out, _ := run(t, "export", "products")
	if code != 0 || !strings.HasPrefix(out, "sku,name,unit,cost,reorder_level,tax_class\n") {
		t.Errorf("products export: %d %q", code, out[:40])
	}
}

func TestExportMovementsOfAnEmptyLog(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"export", "movements"}, &out, &errb, store.NewMemory()); code != 0 || out.String() != "id,seq,sku,warehouse,kind,qty,at\n" {
		t.Errorf("movements export: %d %q %q", code, out.String(), errb.String())
	}
}

func TestQuote(t *testing.T) {
	code, out, _ := run(t, "quote", "TOOL-0001", "1", "US-NY")
	if code != 0 || !strings.HasPrefix(out, "list ") {
		t.Errorf("quote: %d %q", code, out)
	}
	if code, _, _ := run(t, "quote", "TOOL-0001", "1", "MARS"); code != 1 {
		t.Errorf("bad region: %d", code)
	}
}

func TestUnknownCommandAndHelp(t *testing.T) {
	if code, _, errb := run(t, "frobnicate"); code != 2 || !strings.Contains(errb, "usage:") {
		t.Errorf("unknown: %d %q", code, errb)
	}
	if code, out, _ := run(t, "help"); code != 0 || !strings.Contains(out, "commands:") {
		t.Errorf("help: %d", code)
	}
	if code, _, _ := run(t); code != 2 {
		t.Errorf("no args: %d", code)
	}
}
