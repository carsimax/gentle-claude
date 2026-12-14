package store

import (
	"fmt"

	"example.com/inventory/internal/domain"
)

// Reserve holds qty units of sku in a warehouse for an order. Reserved units
// stay in stock but are not Available.
func (m *Memory) Reserve(sku domain.SKU, warehouse string, qty int) error {
	if qty <= 0 {
		return fmt.Errorf("%w: reserve %d", domain.ErrInvalidQty, qty)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.requireKnown(sku, warehouse); err != nil {
		return err
	}
	key := stockKey{sku, warehouse}
	if m.stock[key]-m.reserved(key) < qty {
		return fmt.Errorf("%w: %s in %s has %d available, reservation needs %d",
			domain.ErrInsufficientStock, sku, warehouse, m.stock[key]-m.reserved(key), qty)
	}
	if m.holds == nil {
		m.holds = map[stockKey]int{}
	}
	m.holds[key] += qty
	return nil
}

// Release gives back up to qty reserved units and returns how many it released.
func (m *Memory) Release(sku domain.SKU, warehouse string, qty int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := stockKey{sku, warehouse}
	n := min(qty, m.holds[key])
	if n > 0 {
		m.holds[key] -= n
	}
	return n
}

// Available is the stock of sku in a warehouse minus its reservations.
func (m *Memory) Available(sku domain.SKU, warehouse string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := stockKey{sku, warehouse}
	return m.stock[key] - m.reserved(key)
}

func (m *Memory) reserved(key stockKey) int { return m.holds[key] }
