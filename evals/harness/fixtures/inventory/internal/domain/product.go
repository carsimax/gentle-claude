package domain

import (
	"fmt"
	"strings"
)

// TaxClass decides which tax rate applies to a product.
type TaxClass string

const (
	TaxStandard TaxClass = "standard"
	TaxReduced  TaxClass = "reduced"
	TaxExempt   TaxClass = "exempt"
)

// Product is a catalog entry. Unit and Cost are per unit.
type Product struct {
	SKU          SKU      `json:"sku"`
	Name         string   `json:"name"`
	Unit         Money    `json:"unit"`
	Cost         Money    `json:"cost"`
	ReorderLevel int      `json:"reorder_level"`
	TaxClass     TaxClass `json:"tax_class"`
}

// Validate checks the fields a store needs before it keeps a product.
func (p Product) Validate() error {
	if _, err := ParseSKU(string(p.SKU)); err != nil {
		return err
	}
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("%w: %s has no name", ErrInvalidProduct, p.SKU)
	}
	if p.Unit < 0 || p.Cost < 0 {
		return fmt.Errorf("%w: %s has a negative price", ErrInvalidProduct, p.SKU)
	}
	switch p.TaxClass {
	case TaxStandard, TaxReduced, TaxExempt:
	default:
		return fmt.Errorf("%w: %s has tax class %q", ErrInvalidProduct, p.SKU, p.TaxClass)
	}
	return nil
}
