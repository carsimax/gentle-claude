package store

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"example.com/inventory/internal/domain"
)

// snapshot is the on-disk shape of a store.
type snapshot struct {
	Products   []domain.Product   `json:"products"`
	Warehouses []domain.Warehouse `json:"warehouses"`
	Movements  []domain.Movement  `json:"movements"`
}

// Save writes the whole store as indented JSON.
func (m *Memory) Save(w io.Writer) error {
	snap := snapshot{Products: m.Products(), Warehouses: m.Warehouses(), Movements: m.Movements()}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(snap)
}

// SaveFile writes a snapshot to path through a temporary file, so an interrupted
// save leaves the previous snapshot intact.
func (m *Memory) SaveFile(path string) error {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	if info, err := os.Stat(path); err == nil {
		if err := f.Chmod(info.Mode().Perm()); err != nil {
			f.Close()
			return err
		}
	}
	if err := m.Save(f); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Load replaces the contents of the store with a snapshot. Stock is rebuilt by
// replaying the movements and the per-warehouse counters by counting them.
func (m *Memory) Load(r io.Reader) error {
	var snap snapshot
	if err := json.NewDecoder(r).Decode(&snap); err != nil {
		return fmt.Errorf("decode snapshot: %w", err)
	}
	fresh := NewMemory()
	for _, p := range snap.Products {
		if err := fresh.AddProduct(p); err != nil {
			return err
		}
	}
	for _, w := range snap.Warehouses {
		if err := fresh.AddWarehouse(w); err != nil {
			return err
		}
	}
	for _, mv := range snap.Movements {
		if err := fresh.requireKnown(mv.SKU, mv.Warehouse); err != nil {
			return err
		}
		fresh.stock[stockKey{mv.SKU, mv.Warehouse}] += mv.Delta()
		fresh.counters[mv.Warehouse]++
		fresh.movements = append(fresh.movements, mv)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.products, m.warehouses, m.stock = fresh.products, fresh.warehouses, fresh.stock
	m.movements, m.counters = fresh.movements, fresh.counters
	return nil
}

// LoadFile reads a snapshot from path.
func (m *Memory) LoadFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return m.Load(f)
}
