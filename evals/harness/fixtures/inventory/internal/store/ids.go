package store

import "fmt"

// movementID formats the identifier of the seq-th movement of a warehouse,
// for example MV-000042.
func movementID(seq int) string {
	return fmt.Sprintf("MV-%06d", seq)
}
