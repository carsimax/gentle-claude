package domain

import (
	"fmt"
	"time"
)

// MovementKind says how a movement changes stock.
type MovementKind string

const (
	Receipt MovementKind = "receipt" // stock comes in
	Issue   MovementKind = "issue"   // stock goes out
	Adjust  MovementKind = "adjust"  // signed correction after a count
)

// Movement is one entry of the stock log.
type Movement struct {
	ID        string       `json:"id"`
	SKU       SKU          `json:"sku"`
	Warehouse string       `json:"warehouse"`
	Kind      MovementKind `json:"kind"`
	Qty       int          `json:"qty"`
	At        time.Time    `json:"at"`
	Note      string       `json:"note,omitempty"`
}

// StockLevel is the quantity of one product in one warehouse.
type StockLevel struct {
	SKU       SKU    `json:"sku"`
	Warehouse string `json:"warehouse"`
	Qty       int    `json:"qty"`
}

// Delta is the signed change in stock this movement causes.
func (m Movement) Delta() int {
	if m.Kind == Issue {
		return -m.Qty
	}
	return m.Qty
}

// Validate checks everything except the ID, which the store assigns.
func (m Movement) Validate() error {
	if _, err := ParseSKU(string(m.SKU)); err != nil {
		return err
	}
	if !ValidWarehouseCode(m.Warehouse) {
		return fmt.Errorf("%w: %q", ErrInvalidWarehouse, m.Warehouse)
	}
	switch m.Kind {
	case Receipt, Issue:
		if m.Qty <= 0 {
			return fmt.Errorf("%w: %s needs a positive quantity", ErrInvalidQty, m.Kind)
		}
	case Adjust:
		if m.Qty == 0 {
			return fmt.Errorf("%w: adjust needs a non-zero quantity", ErrInvalidQty)
		}
	default:
		return fmt.Errorf("%w: %q", ErrInvalidKind, m.Kind)
	}
	return nil
}
