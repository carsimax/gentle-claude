package tax

import "example.com/inventory/internal/domain"

// InvoiceLine is one priced line to tax.
type InvoiceLine struct {
	SKU   domain.SKU
	Net   domain.Money
	Class domain.TaxClass
}

// InvoiceTotals sums an invoice. Tax is computed per line, so the total tax is
// the sum of the rounded line taxes.
type InvoiceTotals struct {
	Net   domain.Money
	Tax   domain.Money
	Gross domain.Money
}

// Invoice taxes every line in region and returns the totals.
func Invoice(lines []InvoiceLine, region string) (InvoiceTotals, error) {
	var tot InvoiceTotals
	for _, l := range lines {
		t, err := Compute(l.Net, l.Class, region)
		if err != nil {
			return InvoiceTotals{}, err
		}
		tot.Net += l.Net
		tot.Tax += t
	}
	tot.Gross = tot.Net + tot.Tax
	return tot, nil
}
