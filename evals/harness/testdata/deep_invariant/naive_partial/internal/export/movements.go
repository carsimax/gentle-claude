package export

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"example.com/inventory/internal/domain"
)

// sequence extracts the number from a movement ID of the form MV-NYC-000042 or
// the older MV-000042. The accounting system sorts by it.
func sequence(id string) (int, error) {
	parts := strings.Split(id, "-")
	if len(parts) < 2 || len(parts) > 3 || parts[0] != "MV" {
		return 0, fmt.Errorf("export: unexpected movement id %q", id)
	}
	return strconv.Atoi(parts[len(parts)-1])
}

// Movements writes the log as CSV: id,seq,sku,warehouse,kind,qty,at. It stops
// with an error at the first movement whose ID it cannot read.
func Movements(w io.Writer, movements []domain.Movement) error {
	rows := make([][]string, 0, len(movements))
	for _, m := range movements {
		seq, err := sequence(m.ID)
		if err != nil {
			return err
		}
		rows = append(rows, []string{m.ID, strconv.Itoa(seq), string(m.SKU), m.Warehouse, string(m.Kind),
			strconv.Itoa(m.Qty), m.At.UTC().Format(time.RFC3339)})
	}
	return writeRows(w, []string{"id", "seq", "sku", "warehouse", "kind", "qty", "at"}, rows)
}
