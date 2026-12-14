package store

import (
	"sort"

	"example.com/inventory/internal/domain"
)

// Stock is the quantity of sku in one warehouse.
func (m *Memory) Stock(sku domain.SKU, warehouse string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stock[stockKey{sku, warehouse}]
}

// TotalStock is the quantity of sku across all warehouses.
func (m *Memory) TotalStock(sku domain.SKU) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for k, q := range m.stock {
		if k.sku == sku {
			n += q
		}
	}
	return n
}

// Levels lists every non-zero stock level sorted by SKU then warehouse.
func (m *Memory) Levels() []domain.StockLevel {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.StockLevel
	for k, q := range m.stock {
		if q != 0 {
			out = append(out, domain.StockLevel{SKU: k.sku, Warehouse: k.warehouse, Qty: q})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SKU != out[j].SKU {
			return out[i].SKU < out[j].SKU
		}
		return out[i].Warehouse < out[j].Warehouse
	})
	return out
}
