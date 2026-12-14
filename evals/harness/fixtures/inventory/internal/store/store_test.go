package store

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"example.com/inventory/internal/domain"
)

func newTestStore(t *testing.T) *Memory {
	t.Helper()
	m := NewMemory()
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

func receive(t *testing.T, m *Memory, sku domain.SKU, wh string, qty int) domain.Movement {
	t.Helper()
	mv, err := m.RecordMovement(domain.Movement{SKU: sku, Warehouse: wh, Kind: domain.Receipt, Qty: qty})
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	return mv
}

func TestRecordMovementUpdatesStock(t *testing.T) {
	m := newTestStore(t)
	mv := receive(t, m, "TOOL-0001", "NYC", 10)
	if mv.ID == "" || mv.At.IsZero() {
		t.Fatalf("movement not completed: %+v", mv)
	}
	if _, err := m.RecordMovement(domain.Movement{SKU: "TOOL-0001", Warehouse: "NYC", Kind: domain.Issue, Qty: 4}); err != nil {
		t.Fatal(err)
	}
	if got := m.Stock("TOOL-0001", "NYC"); got != 6 {
		t.Errorf("Stock = %d, want 6", got)
	}
	if got := m.TotalStock("TOOL-0001"); got != 6 {
		t.Errorf("TotalStock = %d, want 6", got)
	}
}

func TestRecordMovementRejections(t *testing.T) {
	m := newTestStore(t)
	receive(t, m, "TOOL-0001", "NYC", 2)
	cases := []struct {
		name string
		mv   domain.Movement
		want error
	}{
		{"unknown product", domain.Movement{SKU: "TOOL-0999", Warehouse: "NYC", Kind: domain.Receipt, Qty: 1}, domain.ErrUnknownProduct},
		{"unknown warehouse", domain.Movement{SKU: "TOOL-0001", Warehouse: "SEA", Kind: domain.Receipt, Qty: 1}, domain.ErrUnknownWarehouse},
		{"oversell", domain.Movement{SKU: "TOOL-0001", Warehouse: "NYC", Kind: domain.Issue, Qty: 3}, domain.ErrInsufficientStock},
		{"bad qty", domain.Movement{SKU: "TOOL-0001", Warehouse: "NYC", Kind: domain.Receipt, Qty: 0}, domain.ErrInvalidQty},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before := len(m.Movements())
			if _, err := m.RecordMovement(c.mv); !errors.Is(err, c.want) {
				t.Fatalf("error = %v, want %v", err, c.want)
			}
			if len(m.Movements()) != before || m.Stock("TOOL-0001", "NYC") != 2 {
				t.Error("a rejected movement changed the store")
			}
		})
	}
}

func TestMovementIDsAreUniqueWithinAWarehouse(t *testing.T) {
	m := newTestStore(t)
	a := receive(t, m, "TOOL-0001", "NYC", 1)
	b := receive(t, m, "TOOL-0002", "NYC", 1)
	if a.ID == b.ID {
		t.Fatalf("two movements share the ID %s", a.ID)
	}
}

func TestMovementIDsUniqueAcrossWarehouses(t *testing.T) {
	m := newTestStore(t)
	nyc := receive(t, m, "TOOL-0001", "NYC", 5)
	lax := receive(t, m, "TOOL-0001", "LAX", 5)
	if nyc.ID == lax.ID {
		t.Fatalf("NYC and LAX both got the ID %s", nyc.ID)
	}
	if !strings.Contains(nyc.ID, "NYC") || !strings.Contains(lax.ID, "LAX") {
		t.Fatalf("IDs should carry the warehouse code, got %s and %s", nyc.ID, lax.ID)
	}
	if got, ok := m.MovementByID(lax.ID); !ok || got.Warehouse != "LAX" {
		t.Errorf("MovementByID(%s) = %+v, %v", lax.ID, got, ok)
	}
}

func TestQueryMovements(t *testing.T) {
	m := newTestStore(t)
	receive(t, m, "TOOL-0001", "NYC", 10)
	receive(t, m, "TOOL-0002", "NYC", 10)
	receive(t, m, "TOOL-0001", "LAX", 10)
	if got := m.QueryMovements(Filter{SKU: "TOOL-0001"}); len(got) != 2 {
		t.Errorf("by SKU: %d", len(got))
	}
	if got := m.QueryMovements(Filter{Warehouse: "NYC"}); len(got) != 2 {
		t.Errorf("by warehouse: %d", len(got))
	}
	got := m.QueryMovements(Filter{Limit: 1})
	if len(got) != 1 || got[0].Warehouse != "LAX" {
		t.Errorf("limit keeps the most recent: %+v", got)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	m := newTestStore(t)
	receive(t, m, "TOOL-0001", "NYC", 10)
	receive(t, m, "TOOL-0001", "LAX", 4)
	var buf bytes.Buffer
	if err := m.Save(&buf); err != nil {
		t.Fatal(err)
	}
	loaded := NewMemory()
	if err := loaded.Load(&buf); err != nil {
		t.Fatal(err)
	}
	if loaded.Stock("TOOL-0001", "NYC") != 10 || loaded.Stock("TOOL-0001", "LAX") != 4 {
		t.Errorf("stock after load: %+v", loaded.Levels())
	}
	if len(loaded.Movements()) != 2 || len(loaded.Products()) != 2 || len(loaded.Warehouses()) != 2 {
		t.Error("load dropped records")
	}
	next := receive(t, loaded, "TOOL-0002", "NYC", 1)
	if _, ok := loaded.MovementByID(next.ID); !ok {
		t.Error("a movement recorded after load cannot be found")
	}
}

func TestLoadRejectsUnknownReferences(t *testing.T) {
	bad := `{"products":[],"warehouses":[],"movements":[{"id":"MV-000001","sku":"TOOL-0001","warehouse":"NYC","kind":"receipt","qty":1}]}`
	if err := NewMemory().Load(strings.NewReader(bad)); !errors.Is(err, domain.ErrUnknownProduct) {
		t.Fatalf("Load error = %v", err)
	}
}
