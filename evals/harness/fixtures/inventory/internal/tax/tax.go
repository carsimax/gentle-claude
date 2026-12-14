package tax

import (
	"fmt"

	"example.com/inventory/internal/domain"
)

// Compute returns the tax on net (cents) for a product class in a region.
// The tax of an exempt class is always zero.
func Compute(net domain.Money, class domain.TaxClass, region string) (domain.Money, error) {
	rate, ok := Regions[region]
	if !ok {
		return 0, fmt.Errorf("tax: unknown region %q", region)
	}
	switch class {
	case domain.TaxExempt:
		return 0, nil
	case domain.TaxReduced:
		return net.Scale(rate.Reduced), nil
	case domain.TaxStandard:
		return net.Scale(rate.Standard), nil
	}
	return 0, fmt.Errorf("tax: unknown tax class %q", class)
}

// Gross returns net plus its tax.
func Gross(net domain.Money, class domain.TaxClass, region string) (domain.Money, error) {
	t, err := Compute(net, class, region)
	if err != nil {
		return 0, err
	}
	return net + t, nil
}
