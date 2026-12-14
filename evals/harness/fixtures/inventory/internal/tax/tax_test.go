package tax

import (
	"testing"

	"example.com/inventory/internal/domain"
)

func TestCompute(t *testing.T) {
	cases := []struct {
		net    domain.Money
		class  domain.TaxClass
		region string
		want   domain.Money
	}{
		{10000, domain.TaxStandard, "US-NY", 887},
		{10000, domain.TaxReduced, "US-NY", 400},
		{10000, domain.TaxExempt, "US-NY", 0},
		{999, domain.TaxStandard, "DE", 190},
		{10000, domain.TaxStandard, "US-OR", 0},
		{0, domain.TaxStandard, "FR", 0},
	}
	for _, c := range cases {
		got, err := Compute(c.net, c.class, c.region)
		if err != nil || got != c.want {
			t.Errorf("Compute(%d, %s, %s) = %d, %v; want %d", c.net, c.class, c.region, got, err, c.want)
		}
	}
}

func TestComputeErrors(t *testing.T) {
	if _, err := Compute(100, domain.TaxStandard, "MARS"); err == nil {
		t.Error("unknown region accepted")
	}
	if _, err := Compute(100, "odd", "DE"); err == nil {
		t.Error("unknown class accepted")
	}
}

func TestGross(t *testing.T) {
	got, err := Gross(10000, domain.TaxStandard, "US-CA")
	if err != nil || got != 10725 {
		t.Errorf("Gross = %d, %v", got, err)
	}
}

func TestValidCertificate(t *testing.T) {
	if !ValidCertificate(" ex-ab12cd34 ") || ValidCertificate("EX-123") || ValidCertificate("XX-AB12CD34") {
		t.Error("certificate validation")
	}
}

func TestInvoiceTaxesEachLine(t *testing.T) {
	lines := []InvoiceLine{
		{SKU: "TOOL-0001", Net: 333, Class: domain.TaxStandard},
		{SKU: "TOOL-0002", Net: 333, Class: domain.TaxStandard},
		{SKU: "BOOK-0001", Net: 1000, Class: domain.TaxReduced},
		{SKU: "SAFE-0001", Net: 500, Class: domain.TaxExempt},
	}
	got, err := Invoice(lines, "DE")
	if err != nil {
		t.Fatal(err)
	}
	// 333 at 19% is 63.27 -> 63 per line; 1000 at 7% is 70.
	if got.Net != 2166 || got.Tax != 63+63+70 || got.Gross != 2166+196 {
		t.Errorf("Invoice = %+v", got)
	}
	if _, err := Invoice(lines, "MARS"); err == nil {
		t.Error("unknown region accepted")
	}
}
