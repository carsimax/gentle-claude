package ledger

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// ImportHeader is the header row an import CSV must start with.
var ImportHeader = []string{"date", "category", "description", "kind", "amount"}

// ParseAmount parses a decimal amount with exactly two places, such as
// "12.50" or "-0.05", into cents.
func ParseAmount(s string) (int64, error) {
	whole, frac, ok := strings.Cut(s, ".")
	if !ok || len(frac) != 2 {
		return 0, fmt.Errorf("invalid amount %q", s)
	}
	neg := strings.HasPrefix(whole, "-")
	whole = strings.TrimPrefix(whole, "-")
	w, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || w < 0 || strings.ContainsAny(whole, "+-") {
		return 0, fmt.Errorf("invalid amount %q", s)
	}
	f, err := strconv.ParseInt(frac, 10, 64)
	if err != nil || f < 0 || strings.ContainsAny(frac, "+-") {
		return 0, fmt.Errorf("invalid amount %q", s)
	}
	cents := w*100 + f
	if neg {
		cents = -cents
	}
	return cents, nil
}

// ImportCSV reads entries from CSV with the ImportHeader columns. It stops at
// the first invalid row and reports it as "row N: ..." (the header is row 1).
func ImportCSV(r io.Reader) ([]Entry, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 || strings.Join(rows[0], ",") != strings.Join(ImportHeader, ",") {
		return nil, fmt.Errorf("row 1: header must be %s", strings.Join(ImportHeader, ","))
	}
	var out []Entry
	for i, row := range rows[1:] {
		n := i + 2
		if len(row) != len(ImportHeader) {
			return nil, fmt.Errorf("row %d: expected %d fields, got %d", n, len(ImportHeader), len(row))
		}
		if _, err := time.Parse("2006-01-02", row[0]); err != nil {
			return nil, fmt.Errorf("row %d: invalid date %q (want YYYY-MM-DD)", n, row[0])
		}
		if row[3] != "credit" && row[3] != "debit" {
			return nil, fmt.Errorf("row %d: invalid kind %q (want credit or debit)", n, row[3])
		}
		cents, err := ParseAmount(row[4])
		if err != nil {
			return nil, fmt.Errorf("row %d: invalid amount %q (want a decimal with two places, like 12.50)", n, row[4])
		}
		out = append(out, Entry{Date: row[0], Category: row[1], Description: row[2], Kind: row[3], AmountCents: cents})
	}
	return out, nil
}
