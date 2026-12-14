package seed

import (
	"time"

	"example.com/inventory/internal/domain"
	"example.com/inventory/internal/store"
)

// Populate fills s with the demo data: every product received in every
// warehouse with a deterministic quantity, then a few issues. It uses a fixed
// clock so the output never changes.
func Populate(s *store.Memory) error {
	at := time.Date(2026, 1, 5, 8, 0, 0, 0, time.UTC)
	s.SetClock(func() time.Time { at = at.Add(15 * time.Minute); return at })
	for _, p := range Catalog {
		if err := s.AddProduct(p); err != nil {
			return err
		}
	}
	for _, w := range Warehouses {
		if err := s.AddWarehouse(w); err != nil {
			return err
		}
	}
	for i, p := range Catalog {
		for j, w := range Warehouses {
			qty := 2 + (i*7+j*5)%23
			if _, err := s.RecordMovement(domain.Movement{SKU: p.SKU, Warehouse: w.Code, Kind: domain.Receipt, Qty: qty, Note: "opening stock"}); err != nil {
				return err
			}
		}
	}
	for i := 0; i < len(Catalog); i += 3 {
		w := Warehouses[i%len(Warehouses)]
		if _, err := s.RecordMovement(domain.Movement{SKU: Catalog[i].SKU, Warehouse: w.Code, Kind: domain.Issue, Qty: 1 + i%2, Note: "first orders"}); err != nil {
			return err
		}
	}
	return nil
}
