package seed

import (
	"testing"

	"example.com/inventory/internal/store"
)

func TestPopulateIsDeterministic(t *testing.T) {
	a, b := store.NewMemory(), store.NewMemory()
	if err := Populate(a); err != nil {
		t.Fatal(err)
	}
	if err := Populate(b); err != nil {
		t.Fatal(err)
	}
	ma, mb := a.Movements(), b.Movements()
	if len(ma) != len(mb) || len(ma) < len(Catalog)*len(Warehouses) {
		t.Fatalf("movements: %d and %d", len(ma), len(mb))
	}
	for i := range ma {
		if ma[i] != mb[i] {
			t.Fatalf("movement %d differs: %+v vs %+v", i, ma[i], mb[i])
		}
	}
	if len(a.Products()) != len(Catalog) || len(a.Warehouses()) != len(Warehouses) {
		t.Error("catalog not loaded")
	}
}

func TestCatalogSKUsAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Catalog {
		if seen[string(p.SKU)] {
			t.Errorf("duplicate SKU %s", p.SKU)
		}
		seen[string(p.SKU)] = true
		if err := p.Validate(); err != nil {
			t.Errorf("%s: %v", p.SKU, err)
		}
	}
}
