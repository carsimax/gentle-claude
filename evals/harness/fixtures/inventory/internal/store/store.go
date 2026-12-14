// Package store keeps the catalog, the stock levels and the movement log in memory.
package store

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"example.com/inventory/internal/domain"
)

type stockKey struct {
	sku       domain.SKU
	warehouse string
}

// Memory is a concurrency-safe in-memory store.
type Memory struct {
	mu         sync.Mutex
	products   map[domain.SKU]domain.Product
	warehouses map[string]domain.Warehouse
	stock      map[stockKey]int
	movements  []domain.Movement
	counters   map[string]int // movements recorded so far, per warehouse
	holds      map[stockKey]int
	clock      func() time.Time
}

// NewMemory returns an empty store that stamps movements with the wall clock.
func NewMemory() *Memory {
	return &Memory{
		products:   map[domain.SKU]domain.Product{},
		warehouses: map[string]domain.Warehouse{},
		stock:      map[stockKey]int{},
		counters:   map[string]int{},
		clock:      time.Now,
	}
}

// SetClock replaces the clock; tests and the seed use it to stay deterministic.
func (m *Memory) SetClock(c func() time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.clock = c
}

// AddProduct stores or replaces a product.
func (m *Memory) AddProduct(p domain.Product) error {
	if err := p.Validate(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.products[p.SKU] = p
	return nil
}

// Product looks a product up by SKU.
func (m *Memory) Product(sku domain.SKU) (domain.Product, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.products[sku]
	return p, ok
}

// Products lists all products sorted by SKU.
func (m *Memory) Products() []domain.Product {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]domain.Product, 0, len(m.products))
	for _, p := range m.products {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SKU < out[j].SKU })
	return out
}

// AddWarehouse stores or replaces a warehouse.
func (m *Memory) AddWarehouse(w domain.Warehouse) error {
	if err := w.Validate(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.warehouses[w.Code] = w
	return nil
}

// Warehouses lists all warehouses sorted by code.
func (m *Memory) Warehouses() []domain.Warehouse {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]domain.Warehouse, 0, len(m.warehouses))
	for _, w := range m.warehouses {
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

func (m *Memory) requireKnown(sku domain.SKU, warehouse string) error {
	if _, ok := m.products[sku]; !ok {
		return fmt.Errorf("%w: %s", domain.ErrUnknownProduct, sku)
	}
	if _, ok := m.warehouses[warehouse]; !ok {
		return fmt.Errorf("%w: %s", domain.ErrUnknownWarehouse, warehouse)
	}
	return nil
}
