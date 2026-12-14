package domain

import "fmt"

// Warehouse is a stock location. Code is three capital letters, e.g. "NYC".
type Warehouse struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Region string `json:"region"`
}

// ValidWarehouseCode reports whether code is three capital ASCII letters.
func ValidWarehouseCode(code string) bool {
	if len(code) != 3 {
		return false
	}
	for _, r := range code {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

// Validate checks the warehouse fields.
func (w Warehouse) Validate() error {
	if !ValidWarehouseCode(w.Code) {
		return fmt.Errorf("%w: %q", ErrInvalidWarehouse, w.Code)
	}
	if w.Name == "" || w.Region == "" {
		return fmt.Errorf("%w: %s needs a name and a region", ErrInvalidWarehouse, w.Code)
	}
	return nil
}
