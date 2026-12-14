package audit

import (
	"bytes"
	"testing"
	"time"
)

func TestRecordFormat(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf).WithClock(func() time.Time { return time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC) })
	l.Record("movement.recorded", map[string]string{"warehouse": "NYC", "sku": "TOOL-0001"})
	want := "2026-03-01T09:00:00Z movement.recorded sku=\"TOOL-0001\" warehouse=\"NYC\"\n"
	if buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

func TestNilWriterDiscards(t *testing.T) {
	New(nil).Record("x", nil)
}
