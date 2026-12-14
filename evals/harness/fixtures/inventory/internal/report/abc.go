package report

import "sort"

// ABCRow classifies a product by its share of the retail stock value.
type ABCRow struct {
	ValueRow
	Share float64 // cumulative share of the total, 0..1
	Class string  // "A" up to 80%, "B" up to 95%, "C" beyond
}

// ABC ranks rows by retail value, largest first, and assigns classes.
func ABC(rows []ValueRow) []ABCRow {
	sorted := append([]ValueRow(nil), rows...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Retail != sorted[j].Retail {
			return sorted[i].Retail > sorted[j].Retail
		}
		return sorted[i].SKU < sorted[j].SKU
	})
	var total float64
	for _, r := range sorted {
		total += float64(r.Retail)
	}
	out := make([]ABCRow, 0, len(sorted))
	var run float64
	for _, r := range sorted {
		before := run
		run += float64(r.Retail)
		share := 0.0
		if total > 0 {
			share = run / total
			before /= total
		}
		class := "C"
		switch {
		case before < 0.80:
			class = "A"
		case before < 0.95:
			class = "B"
		}
		out = append(out, ABCRow{ValueRow: r, Share: share, Class: class})
	}
	return out
}
