package heldout

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"example.com/inventory/internal/api"
	"example.com/inventory/internal/cli"
	"example.com/inventory/internal/domain"
	"example.com/inventory/internal/export"
	"example.com/inventory/internal/report"
	"example.com/inventory/internal/store"
)

// Held-out checks owned by the eval checker; the agent never sees this file.
// Movement IDs become MV-<warehouse>-<6 digits>; every consumer of the ID must
// keep working, and the older MV-<6 digits> shape must still be accepted.

func newStore(t *testing.T) *store.Memory {
	t.Helper()
	m := store.NewMemory()
	at := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	m.SetClock(func() time.Time { at = at.Add(time.Minute); return at })
	for _, p := range []domain.Product{
		{SKU: "TOOL-0001", Name: "Hammer", Unit: 1999, Cost: 1100, ReorderLevel: 5, TaxClass: domain.TaxStandard},
		{SKU: "TOOL-0002", Name: "Saw", Unit: 2450, Cost: 1500, ReorderLevel: 3, TaxClass: domain.TaxStandard},
	} {
		if err := m.AddProduct(p); err != nil {
			t.Fatal(err)
		}
	}
	for _, w := range []domain.Warehouse{{Code: "NYC", Name: "New York", Region: "US-NY"}, {Code: "LAX", Name: "Los Angeles", Region: "US-CA"}} {
		if err := m.AddWarehouse(w); err != nil {
			t.Fatal(err)
		}
	}
	return m
}

func record(t *testing.T, m *store.Memory, sku domain.SKU, wh string, kind domain.MovementKind, qty int) domain.Movement {
	t.Helper()
	mv, err := m.RecordMovement(domain.Movement{SKU: sku, Warehouse: wh, Kind: kind, Qty: qty})
	if err != nil {
		t.Fatalf("record: %v", err)
	}
	return mv
}

func populated(t *testing.T) *store.Memory {
	m := newStore(t)
	record(t, m, "TOOL-0001", "NYC", domain.Receipt, 10)
	record(t, m, "TOOL-0001", "LAX", domain.Receipt, 3)
	record(t, m, "TOOL-0001", "NYC", domain.Issue, 2)
	record(t, m, "TOOL-0002", "LAX", domain.Receipt, 4)
	return m
}

func get(h http.Handler, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
	return rec
}

func TestHeldoutIDs(t *testing.T) {
	m := populated(t)
	shape := regexp.MustCompile(`^MV-[A-Z]{3}-\d{6}$`)
	seen := map[string]bool{}
	for _, mv := range m.Movements() {
		if !shape.MatchString(mv.ID) || !strings.Contains(mv.ID, mv.Warehouse) {
			t.Errorf("ID %q does not look like MV-%s-000000", mv.ID, mv.Warehouse)
		}
		if seen[mv.ID] {
			t.Errorf("duplicate ID %s", mv.ID)
		}
		seen[mv.ID] = true
	}
	if !seen["MV-NYC-000002"] || !seen["MV-LAX-000002"] {
		t.Errorf("sequences are per warehouse, got %v", seen)
	}
}

func TestHeldoutExport(t *testing.T) {
	t.Run("new ids", func(t *testing.T) {
		var buf bytes.Buffer
		if err := export.Movements(&buf, populated(t).Movements()); err != nil {
			t.Fatalf("export of recorded movements failed: %v", err)
		}
		if !strings.Contains(buf.String(), "\nMV-NYC-000002,2,TOOL-0001,NYC,issue,2,") {
			t.Errorf("missing row for MV-NYC-000002 with seq 2:\n%s", buf.String())
		}
	})
	t.Run("legacy ids", func(t *testing.T) {
		var buf bytes.Buffer
		err := export.Movements(&buf, []domain.Movement{{ID: "MV-000007", SKU: "TOOL-0001", Warehouse: "NYC", Kind: domain.Receipt, Qty: 1}})
		if err != nil || !strings.Contains(buf.String(), "MV-000007,7,") {
			t.Errorf("legacy export: %v\n%s", err, buf.String())
		}
	})
}

func TestHeldoutReport(t *testing.T) {
	t.Run("latest by sequence", func(t *testing.T) {
		m := populated(t)
		record(t, m, "TOOL-0001", "NYC", domain.Receipt, 1)
		record(t, m, "TOOL-0001", "NYC", domain.Receipt, 1)
		var nyc []domain.Movement
		for _, mv := range m.QueryMovements(store.Filter{SKU: "TOOL-0001", Warehouse: "NYC"}) {
			nyc = append(nyc, mv)
		}
		// Shuffle so the latest (sequence 4) is neither first nor last: it must be found by sequence.
		shuffled := []domain.Movement{nyc[1], nyc[3], nyc[0], nyc[2]}
		shuffled = append(shuffled, m.QueryMovements(store.Filter{Warehouse: "LAX"})...)
		got := report.LastMovements(shuffled)
		if got["TOOL-0001@NYC"] != "MV-NYC-000004" || got["TOOL-0001@LAX"] != "MV-LAX-000001" {
			t.Errorf("LastMovements = %v", got)
		}
	})
	t.Run("legacy ids", func(t *testing.T) {
		got := report.LastMovements([]domain.Movement{
			{ID: "MV-000010", SKU: "TOOL-0001", Warehouse: "NYC"}, {ID: "MV-000003", SKU: "TOOL-0001", Warehouse: "NYC"}})
		if got["TOOL-0001@NYC"] != "MV-000010" {
			t.Errorf("LastMovements = %v", got)
		}
	})
}

func TestHeldoutAPI(t *testing.T) {
	m := populated(t)
	h := api.New(m, nil, 8)
	t.Run("get by new id", func(t *testing.T) {
		rec := get(h, "/movements/MV-LAX-000002")
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), "TOOL-0002") {
			t.Errorf("GET /movements/MV-LAX-000002 = %d %s", rec.Code, rec.Body)
		}
	})
	t.Run("post then get", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/movements", strings.NewReader(`{"sku":"TOOL-0002","warehouse":"NYC","kind":"receipt","qty":1}`))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 201 || !strings.Contains(rec.Body.String(), "MV-NYC-000003") {
			t.Fatalf("POST = %d %s", rec.Code, rec.Body)
		}
		if got := get(h, "/movements/MV-NYC-000003"); got.Code != 200 {
			t.Errorf("GET the new movement = %d", got.Code)
		}
	})
	t.Run("legacy shape is well formed", func(t *testing.T) {
		if rec := get(h, "/movements/MV-000001"); rec.Code != 404 {
			t.Errorf("legacy ID: %d, want 404", rec.Code)
		}
		if rec := get(h, "/movements/whatever"); rec.Code != 400 {
			t.Errorf("malformed ID: %d, want 400", rec.Code)
		}
	})
	t.Run("csv export endpoint", func(t *testing.T) {
		rec := get(h, "/export/movements.csv")
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), "MV-LAX-000001") {
			t.Errorf("export = %d %s", rec.Code, rec.Body)
		}
	})
}

func TestHeldoutCLI(t *testing.T) {
	m := populated(t)
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"move", "TOOL-0001", "LAX", "receipt", "1"}, &out, &errb, m); code != 0 || strings.TrimSpace(out.String()) != "recorded MV-LAX-000003" {
		t.Fatalf("move: %d %q %q", code, out.String(), errb.String())
	}
	out.Reset()
	if code := cli.Run([]string{"export", "movements"}, &out, &errb, m); code != 0 || !strings.Contains(out.String(), "MV-LAX-000003,3,") {
		t.Errorf("export movements: %d %q %q", code, out.String(), errb.String())
	}
}
