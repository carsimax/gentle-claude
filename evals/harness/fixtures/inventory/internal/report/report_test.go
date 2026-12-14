package report

import (
	"bytes"
	"strings"
	"testing"

	"example.com/inventory/internal/domain"
)

var products = []domain.Product{
	{SKU: "TOOL-0001", Name: "Hammer", Unit: 2000, Cost: 1000, ReorderLevel: 10},
	{SKU: "TOOL-0002", Name: "Saw", Unit: 3000, Cost: 1800, ReorderLevel: 2},
	{SKU: "TOOL-0003", Name: "Level", Unit: 500, Cost: 200},
}

var levels = []domain.StockLevel{
	{SKU: "TOOL-0001", Warehouse: "NYC", Qty: 4},
	{SKU: "TOOL-0001", Warehouse: "LAX", Qty: 3},
	{SKU: "TOOL-0002", Warehouse: "NYC", Qty: 5},
}

func TestValuation(t *testing.T) {
	rows := Valuation(products, levels)
	if len(rows) != 2 || rows[0].Qty != 7 || rows[0].AtCost != 7000 || rows[0].Retail != 14000 {
		t.Fatalf("rows = %+v", rows)
	}
	cost, retail := TotalValue(rows)
	if cost != 16000 || retail != 29000 {
		t.Errorf("totals = %d, %d", cost, retail)
	}
}

func TestLowStock(t *testing.T) {
	got := LowStock(products, levels)
	if len(got) != 1 || got[0].SKU != "TOOL-0001" || got[0].Short != 3 {
		t.Fatalf("LowStock = %+v", got)
	}
}

func TestLastMovementsUsesSequence(t *testing.T) {
	movs := []domain.Movement{
		{ID: "MV-000003", SKU: "TOOL-0001", Warehouse: "NYC"},
		{ID: "MV-000010", SKU: "TOOL-0001", Warehouse: "NYC"},
		{ID: "MV-000002", SKU: "TOOL-0001", Warehouse: "NYC"},
		{ID: "MV-000001", SKU: "TOOL-0001", Warehouse: "LAX"},
	}
	got := LastMovements(movs)
	if got["TOOL-0001@NYC"] != "MV-000010" || got["TOOL-0001@LAX"] != "MV-000001" {
		t.Errorf("LastMovements = %v", got)
	}
}

func TestTurnover(t *testing.T) {
	movs := []domain.Movement{
		{SKU: "TOOL-0002", Kind: domain.Issue, Qty: 5},
		{SKU: "TOOL-0001", Kind: domain.Issue, Qty: 2},
		{SKU: "TOOL-0001", Kind: domain.Issue, Qty: 4},
		{SKU: "TOOL-0003", Kind: domain.Receipt, Qty: 9},
	}
	rows := Turnover(movs)
	if len(rows) != 2 || rows[0].SKU != "TOOL-0001" || rows[0].Issued != 6 {
		t.Errorf("Turnover = %+v", rows)
	}
}

func TestABC(t *testing.T) {
	rows := ABC([]ValueRow{{SKU: "A-1", Retail: 100}, {SKU: "B-1", Retail: 850}, {SKU: "C-1", Retail: 50}})
	classes := []string{rows[0].Class, rows[1].Class, rows[2].Class}
	if rows[0].SKU != "B-1" || strings.Join(classes, "") != "ABC" {
		t.Errorf("ABC = %+v", rows)
	}
	if len(ABC(nil)) != 0 {
		t.Error("ABC(nil)")
	}
}

func TestWriteValuationAndLowStock(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteValuation(&buf, Valuation(products, levels)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "TOTAL") || !strings.Contains(buf.String(), "290.00") {
		t.Errorf("valuation table:\n%s", buf.String())
	}
	buf.Reset()
	_ = WriteLowStock(&buf, nil)
	if buf.String() != "nothing below its reorder level\n" {
		t.Errorf("empty low stock: %q", buf.String())
	}
}

func TestMarginsThinnestFirst(t *testing.T) {
	rows := Margins(products)
	if len(rows) != 3 || rows[0].SKU != "TOOL-0002" || rows[0].MarginBP != 4000 {
		t.Errorf("Margins = %+v", rows)
	}
}
