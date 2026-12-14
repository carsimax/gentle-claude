package api

import (
	"fmt"
	"net/http"

	"example.com/inventory/internal/domain"
)

func (s *Server) listProducts(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Products())
}

func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) {
	sku, err := domain.ParseSKU(r.PathValue("sku"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	p, ok := s.store.Product(sku)
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Errorf("%w: %s", domain.ErrUnknownProduct, sku))
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) stock(w http.ResponseWriter, r *http.Request) {
	if raw := r.URL.Query().Get("sku"); raw != "" {
		sku, err := domain.ParseSKU(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]int{"total": s.store.TotalStock(sku)})
		return
	}
	writeJSON(w, http.StatusOK, s.store.Levels())
}
