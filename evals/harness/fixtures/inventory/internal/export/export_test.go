package export

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"example.com/inventory/internal/domain"
	"example.com/inventory/internal/report"
)

func TestProducts(t *testing.T) {
	var buf bytes.Buffer
	err := Products(&buf, []domain.Product{{SKU: "TOOL-0001", Name: "Hammer, claw", Unit: 1999, Cost: 1100, ReorderLevel: 5, TaxClass: domain.TaxStandard}})
	if err != nil {
		t.Fatal(err)
	}
	want := "sku,name,unit,cost,reorder_level,tax_class\nTOOL-0001,\"Hammer, claw\",19.99,11.00,5,standard\n"
	if buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

func TestMovements(t *testing.T) {
	at := time.Date(2026, 3, 1, 9, 30, 0, 0, time.UTC)
	var buf bytes.Buffer
	err := Movements(&buf, []domain.Movement{
		{ID: "MV-000007", SKU: "TOOL-0001", Warehouse: "NYC", Kind: domain.Receipt, Qty: 12, At: at},
		{ID: "MV-000008", SKU: "TOOL-0001", Warehouse: "NYC", Kind: domain.Issue, Qty: 2, At: at},
	})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 || lines[1] != "MV-000007,7,TOOL-0001,NYC,receipt,12,2026-03-01T09:30:00Z" {
		t.Errorf("output:\n%s", buf.String())
	}
}

func TestMovementsRejectsUnreadableIDs(t *testing.T) {
	var buf bytes.Buffer
	err := Movements(&buf, []domain.Movement{{ID: "garbage", SKU: "TOOL-0001", Warehouse: "NYC", Kind: domain.Receipt, Qty: 1}})
	if err == nil || !strings.Contains(err.Error(), "garbage") {
		t.Fatalf("error = %v", err)
	}
}

func TestJSONLines(t *testing.T) {
	var buf bytes.Buffer
	if err := JSONLines(&buf, []domain.StockLevel{{SKU: "TOOL-0001", Warehouse: "NYC", Qty: 3}}); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "{\"sku\":\"TOOL-0001\",\"warehouse\":\"NYC\",\"qty\":3}\n" {
		t.Errorf("got %q", buf.String())
	}
}

func TestValuation(t *testing.T) {
	var buf bytes.Buffer
	rows := []report.ValueRow{{SKU: "TOOL-0001", Name: "Hammer", Qty: 7, AtCost: 7700, Retail: 13993}}
	if err := Valuation(&buf, rows); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(buf.String(), "TOOL-0001,Hammer,7,77.00,139.93\n") {
		t.Errorf("got %q", buf.String())
	}
}
