package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"

	"example.com/inventory/internal/domain"
	"example.com/inventory/internal/export"
	"example.com/inventory/internal/store"
)

// movementIDPattern is the shape of the IDs the store hands out.
var movementIDPattern = regexp.MustCompile(`^MV-(?:[A-Z]{3}-)?\d{6}$`)

func (s *Server) postMovement(w http.ResponseWriter, r *http.Request) {
	var mv domain.Movement
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&mv); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("bad body: %w", err))
		return
	}
	mv.ID = "" // the store assigns it
	got, err := s.store.RecordMovement(mv)
	if err != nil {
		writeError(w, statusFor(err), err)
		return
	}
	s.audit.Record("movement.recorded", map[string]string{"id": got.ID, "sku": string(got.SKU), "warehouse": got.Warehouse})
	writeJSON(w, http.StatusCreated, got)
}

func (s *Server) listMovements(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.Filter{Warehouse: q.Get("warehouse"), Kind: domain.MovementKind(q.Get("kind"))}
	if raw := q.Get("sku"); raw != "" {
		sku, err := domain.ParseSKU(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		f.SKU = sku
	}
	if raw := q.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			writeError(w, http.StatusBadRequest, fmt.Errorf("limit must be a positive integer"))
			return
		}
		f.Limit = n
	}
	writeJSON(w, http.StatusOK, s.store.QueryMovements(f))
}

func (s *Server) getMovement(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !movementIDPattern.MatchString(id) {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid movement id %q", id))
		return
	}
	mv, ok := s.store.MovementByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Errorf("no movement %s", id))
		return
	}
	writeJSON(w, http.StatusOK, mv)
}

func (s *Server) exportMovements(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/csv")
	var buf bytesBuffer
	if err := export.Movements(&buf, s.store.Movements()); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	_, _ = w.Write(buf.b)
}

// bytesBuffer collects the export so a failure can still send a clean error status.
type bytesBuffer struct{ b []byte }

func (b *bytesBuffer) Write(p []byte) (int, error) { b.b = append(b.b, p...); return len(p), nil }
