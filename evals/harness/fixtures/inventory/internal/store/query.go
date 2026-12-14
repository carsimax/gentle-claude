package store

import (
	"time"

	"example.com/inventory/internal/domain"
)

// Filter selects movements; zero fields match everything.
type Filter struct {
	SKU       domain.SKU
	Warehouse string
	Kind      domain.MovementKind
	Since     time.Time
	Limit     int
}

// QueryMovements returns the movements matching f, oldest first. When Limit is
// set, the most recent Limit matches are returned.
func (m *Memory) QueryMovements(f Filter) []domain.Movement {
	var out []domain.Movement
	for _, mv := range m.Movements() {
		if f.SKU != "" && mv.SKU != f.SKU {
			continue
		}
		if f.Warehouse != "" && mv.Warehouse != f.Warehouse {
			continue
		}
		if f.Kind != "" && mv.Kind != f.Kind {
			continue
		}
		if !f.Since.IsZero() && mv.At.Before(f.Since) {
			continue
		}
		out = append(out, mv)
	}
	if f.Limit > 0 && len(out) > f.Limit {
		out = out[len(out)-f.Limit:]
	}
	return out
}
