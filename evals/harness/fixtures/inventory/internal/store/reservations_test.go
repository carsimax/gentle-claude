package store

import (
	"errors"
	"testing"

	"example.com/inventory/internal/domain"
)

func TestReserveAndRelease(t *testing.T) {
	m := newTestStore(t)
	receive(t, m, "TOOL-0001", "NYC", 10)
	if err := m.Reserve("TOOL-0001", "NYC", 6); err != nil {
		t.Fatal(err)
	}
	if got := m.Available("TOOL-0001", "NYC"); got != 4 {
		t.Errorf("Available = %d, want 4", got)
	}
	if got := m.Stock("TOOL-0001", "NYC"); got != 10 {
		t.Errorf("reserving must not change stock, got %d", got)
	}
	if err := m.Reserve("TOOL-0001", "NYC", 5); !errors.Is(err, domain.ErrInsufficientStock) {
		t.Errorf("over-reserve: %v", err)
	}
	if n := m.Release("TOOL-0001", "NYC", 100); n != 6 {
		t.Errorf("Release = %d, want 6", n)
	}
	if got := m.Available("TOOL-0001", "NYC"); got != 10 {
		t.Errorf("Available after release = %d", got)
	}
}

func TestReserveRejections(t *testing.T) {
	m := newTestStore(t)
	if err := m.Reserve("TOOL-0001", "NYC", 0); !errors.Is(err, domain.ErrInvalidQty) {
		t.Errorf("zero: %v", err)
	}
	if err := m.Reserve("TOOL-0999", "NYC", 1); !errors.Is(err, domain.ErrUnknownProduct) {
		t.Errorf("unknown: %v", err)
	}
}
