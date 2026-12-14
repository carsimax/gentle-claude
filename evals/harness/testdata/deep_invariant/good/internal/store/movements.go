package store

import (
	"fmt"

	"example.com/inventory/internal/domain"
)

// RecordMovement validates mv, applies it to the stock, appends it to the log
// and returns it with its ID and timestamp filled in.
func (m *Memory) RecordMovement(mv domain.Movement) (domain.Movement, error) {
	if err := mv.Validate(); err != nil {
		return domain.Movement{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.requireKnown(mv.SKU, mv.Warehouse); err != nil {
		return domain.Movement{}, err
	}
	key := stockKey{mv.SKU, mv.Warehouse}
	next := m.stock[key] + mv.Delta()
	if next < 0 {
		return domain.Movement{}, fmt.Errorf("%w: %s in %s has %d, movement needs %d",
			domain.ErrInsufficientStock, mv.SKU, mv.Warehouse, m.stock[key], -mv.Delta())
	}
	m.counters[mv.Warehouse]++
	mv.ID = movementID(mv.Warehouse, m.counters[mv.Warehouse])
	if mv.At.IsZero() {
		mv.At = m.clock()
	}
	m.stock[key] = next
	m.movements = append(m.movements, mv)
	return mv, nil
}

// Movements returns a copy of the log in the order it was recorded.
func (m *Memory) Movements() []domain.Movement {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]domain.Movement(nil), m.movements...)
}

// MovementByID finds one movement.
func (m *Memory) MovementByID(id string) (domain.Movement, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, mv := range m.movements {
		if mv.ID == id {
			return mv, true
		}
	}
	return domain.Movement{}, false
}
