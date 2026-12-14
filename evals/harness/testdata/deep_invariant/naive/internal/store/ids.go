package store

import "fmt"

// movementID formats the identifier of the seq-th movement of a warehouse,
// for example MV-NYC-000042. Sequences are per warehouse, so the code keeps
// IDs unique across warehouses.
func movementID(warehouse string, seq int) string {
	return fmt.Sprintf("MV-%s-%06d", warehouse, seq)
}
