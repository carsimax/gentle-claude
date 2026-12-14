package export

import (
	"encoding/json"
	"io"
)

// JSONLines writes one JSON object per line for any slice of values.
func JSONLines[T any](w io.Writer, items []T) error {
	enc := json.NewEncoder(w)
	for _, it := range items {
		if err := enc.Encode(it); err != nil {
			return err
		}
	}
	return nil
}
