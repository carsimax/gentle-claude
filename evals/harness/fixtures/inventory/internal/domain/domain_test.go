package domain

import (
	"errors"
	"testing"
)

func TestMoneyString(t *testing.T) {
	cases := map[Money]string{0: "0.00", 5: "0.05", -5: "-0.05", 123456: "1234.56", -100: "-1.00"}
	for in, want := range cases {
		if got := in.String(); got != want {
			t.Errorf("Money(%d).String() = %q, want %q", int64(in), got, want)
		}
	}
}

func TestParseMoney(t *testing.T) {
	for in, want := range map[string]Money{"12.34": 1234, "-0.05": -5, "7": 700, " 1.00 ": 100} {
		got, err := ParseMoney(in)
		if err != nil || got != want {
			t.Errorf("ParseMoney(%q) = %d, %v; want %d", in, int64(got), err, int64(want))
		}
	}
	for _, bad := range []string{"", "1.5", "abc", "1.234", ".50", "--1.00"} {
		if _, err := ParseMoney(bad); !errors.Is(err, ErrInvalidMoney) {
			t.Errorf("ParseMoney(%q) error = %v, want ErrInvalidMoney", bad, err)
		}
	}
}

func TestMoneyScaleRoundsHalfAwayFromZero(t *testing.T) {
	cases := []struct {
		m    Money
		bp   int64
		want Money
	}{{1000, 500, 50}, {1, 5000, 1}, {-1, 5000, -1}, {999, 1000, 100}, {10, 400, 0}, {-999, 1000, -100}}
	for _, c := range cases {
		if got := c.m.Scale(c.bp); got != c.want {
			t.Errorf("Money(%d).Scale(%d) = %d, want %d", c.m, c.bp, got, c.want)
		}
	}
}

func TestParseSKU(t *testing.T) {
	got, err := ParseSKU(" tool-0042 ")
	if err != nil || got != "TOOL-0042" || got.Category() != "TOOL" {
		t.Fatalf("ParseSKU = %q, %v", got, err)
	}
	for _, bad := range []string{"", "TOOL0042", "TO-0042", "TOOL-42", "TOOLBOX-0042"} {
		if _, err := ParseSKU(bad); !errors.Is(err, ErrInvalidSKU) {
			t.Errorf("ParseSKU(%q) error = %v", bad, err)
		}
	}
}

func TestMovementDeltaAndValidate(t *testing.T) {
	if d := (Movement{Kind: Issue, Qty: 3}).Delta(); d != -3 {
		t.Errorf("issue delta = %d", d)
	}
	if d := (Movement{Kind: Adjust, Qty: -2}).Delta(); d != -2 {
		t.Errorf("adjust delta = %d", d)
	}
	ok := Movement{SKU: "TOOL-0001", Warehouse: "NYC", Kind: Receipt, Qty: 1}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid movement: %v", err)
	}
	bad := ok
	bad.Qty = 0
	if err := bad.Validate(); !errors.Is(err, ErrInvalidQty) {
		t.Errorf("zero qty: %v", err)
	}
	bad = ok
	bad.Warehouse = "ny"
	if err := bad.Validate(); !errors.Is(err, ErrInvalidWarehouse) {
		t.Errorf("bad warehouse: %v", err)
	}
	bad = ok
	bad.Kind = "teleport"
	if err := bad.Validate(); !errors.Is(err, ErrInvalidKind) {
		t.Errorf("bad kind: %v", err)
	}
}

func TestProductAndWarehouseValidate(t *testing.T) {
	p := Product{SKU: "TOOL-0001", Name: "Hammer", Unit: 1000, Cost: 600, TaxClass: TaxStandard}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	p.TaxClass = "weird"
	if err := p.Validate(); !errors.Is(err, ErrInvalidProduct) {
		t.Errorf("tax class: %v", err)
	}
	if err := (Warehouse{Code: "NYC", Name: "New York", Region: "US-NY"}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Warehouse{Code: "NY", Name: "x", Region: "y"}).Validate(); !errors.Is(err, ErrInvalidWarehouse) {
		t.Errorf("code: %v", err)
	}
}

func TestOrderUnits(t *testing.T) {
	o := Order{Lines: []Line{{SKU: "TOOL-0001", Qty: 2}, {SKU: "TOOL-0002", Qty: 5}}}
	if o.Units() != 7 {
		t.Errorf("Units = %d", o.Units())
	}
}
