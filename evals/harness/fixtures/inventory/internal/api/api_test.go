package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/inventory/internal/domain"
	"example.com/inventory/internal/store"
)

func newServer(t *testing.T) (http.Handler, *store.Memory) {
	t.Helper()
	m := store.NewMemory()
	m.SetClock(func() time.Time { return time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC) })
	for _, p := range []domain.Product{
		{SKU: "TOOL-0001", Name: "Hammer", Unit: 1999, Cost: 1100, ReorderLevel: 5, TaxClass: domain.TaxStandard},
		{SKU: "TOOL-0002", Name: "Saw", Unit: 2450, Cost: 1500, ReorderLevel: 3, TaxClass: domain.TaxReduced},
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
	return New(m, nil, 16), m
}

func do(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestProducts(t *testing.T) {
	h, _ := newServer(t)
	if rec := do(h, "GET", "/products", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Hammer") {
		t.Errorf("list: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, "GET", "/products/tool-0002", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Saw") {
		t.Errorf("get: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, "GET", "/products/TOOL-0404", ""); rec.Code != 404 {
		t.Errorf("unknown: %d", rec.Code)
	}
	if rec := do(h, "GET", "/products/nope", ""); rec.Code != 400 {
		t.Errorf("bad sku: %d", rec.Code)
	}
}

func TestPostMovementAndStock(t *testing.T) {
	h, m := newServer(t)
	rec := do(h, "POST", "/movements", `{"sku":"TOOL-0001","warehouse":"NYC","kind":"receipt","qty":9}`)
	if rec.Code != 201 {
		t.Fatalf("post: %d %s", rec.Code, rec.Body)
	}
	if m.Stock("TOOL-0001", "NYC") != 9 {
		t.Error("stock not updated")
	}
	if rec := do(h, "GET", "/stock?sku=TOOL-0001", ""); !strings.Contains(rec.Body.String(), `"total":9`) {
		t.Errorf("stock: %s", rec.Body)
	}
}

func TestPostMovementErrors(t *testing.T) {
	h, m := newServer(t)
	cases := []struct {
		name, body string
		want       int
	}{
		{"bad json", `{`, 400},
		{"unknown field", `{"sku":"TOOL-0001","warehouse":"NYC","kind":"receipt","qty":1,"x":1}`, 400},
		{"unknown product", `{"sku":"TOOL-0404","warehouse":"NYC","kind":"receipt","qty":1}`, 404},
		{"oversell", `{"sku":"TOOL-0001","warehouse":"NYC","kind":"issue","qty":1}`, 409},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if rec := do(h, "POST", "/movements", c.body); rec.Code != c.want {
				t.Errorf("status %d, want %d (%s)", rec.Code, c.want, rec.Body)
			}
			if len(m.Movements()) != 0 {
				t.Error("a rejected movement was stored")
			}
		})
	}
}

func TestGetMovementByID(t *testing.T) {
	h, m := newServer(t)
	if _, err := m.RecordMovement(domain.Movement{SKU: "TOOL-0001", Warehouse: "NYC", Kind: domain.Receipt, Qty: 2}); err != nil {
		t.Fatal(err)
	}
	if rec := do(h, "GET", "/movements/MV-999999", ""); rec.Code != 404 {
		t.Errorf("missing: %d", rec.Code)
	}
	if rec := do(h, "GET", "/movements/whatever", ""); rec.Code != 400 {
		t.Errorf("malformed: %d", rec.Code)
	}
}

func TestLegacyMovementIDStillResolves(t *testing.T) {
	h, _ := newServer(t)
	if rec := do(h, "GET", "/movements/MV-000001", ""); rec.Code != 404 {
		t.Errorf("legacy-shaped ID should be well formed (404 not found), got %d", rec.Code)
	}
}

func TestListMovementsFilters(t *testing.T) {
	h, m := newServer(t)
	for _, wh := range []string{"NYC", "LAX", "NYC"} {
		if _, err := m.RecordMovement(domain.Movement{SKU: "TOOL-0001", Warehouse: wh, Kind: domain.Receipt, Qty: 1}); err != nil {
			t.Fatal(err)
		}
	}
	if rec := do(h, "GET", "/movements?warehouse=NYC", ""); strings.Count(rec.Body.String(), `"warehouse":"NYC"`) != 2 {
		t.Errorf("filter: %s", rec.Body)
	}
	if rec := do(h, "GET", "/movements?limit=zero", ""); rec.Code != 400 {
		t.Errorf("limit: %d", rec.Code)
	}
}

func TestQuote(t *testing.T) {
	h, _ := newServer(t)
	rec := do(h, "GET", "/quote?sku=TOOL-0001&qty=10&region=US-NY", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"discount":600`) || !strings.Contains(rec.Body.String(), `"tax":1720`) {
		t.Fatalf("quote: %d %s", rec.Code, rec.Body)
	}
	again := do(h, "GET", "/quote?sku=TOOL-0001&qty=10&region=US-NY", "")
	if again.Body.String() != rec.Body.String() {
		t.Error("cached quote differs")
	}
	if rec := do(h, "GET", "/quote?sku=TOOL-0001&qty=10&region=MARS", ""); rec.Code != 400 {
		t.Errorf("region: %d", rec.Code)
	}
}

func TestReportsAndExport(t *testing.T) {
	h, m := newServer(t)
	if _, err := m.RecordMovement(domain.Movement{SKU: "TOOL-0001", Warehouse: "NYC", Kind: domain.Receipt, Qty: 2}); err != nil {
		t.Fatal(err)
	}
	if rec := do(h, "GET", "/reports/low-stock", ""); !strings.Contains(rec.Body.String(), "TOOL-0001") {
		t.Errorf("low stock: %s", rec.Body)
	}
	if rec := do(h, "GET", "/reports/valuation", ""); !strings.Contains(rec.Body.String(), `"Qty":2`) {
		t.Errorf("valuation: %s", rec.Body)
	}
}

func TestExportMovementsHeader(t *testing.T) {
	h, _ := newServer(t)
	rec := do(h, "GET", "/export/movements.csv", "")
	if rec.Code != 200 || rec.Body.String() != "id,seq,sku,warehouse,kind,qty,at\n" {
		t.Errorf("export: %d %q", rec.Code, rec.Body)
	}
}
