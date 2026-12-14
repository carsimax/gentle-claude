// Package api serves the inventory over HTTP with JSON bodies.
package api

import (
	"net/http"

	"example.com/inventory/internal/audit"
	"example.com/inventory/internal/cache"
	"example.com/inventory/internal/store"
)

// Server wires the handlers to a store.
type Server struct {
	store  *store.Memory
	audit  *audit.Log
	quotes *cache.LRU[string, quoteBody]
}

// New builds the HTTP handler. audit may be nil.
func New(s *store.Memory, a *audit.Log, cacheSize int) http.Handler {
	if a == nil {
		a = audit.New(nil)
	}
	srv := &Server{store: s, audit: a, quotes: cache.NewLRU[string, quoteBody](cacheSize)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /products", srv.listProducts)
	mux.HandleFunc("GET /products/{sku}", srv.getProduct)
	mux.HandleFunc("GET /stock", srv.stock)
	mux.HandleFunc("POST /movements", srv.postMovement)
	mux.HandleFunc("GET /movements", srv.listMovements)
	mux.HandleFunc("GET /movements/{id}", srv.getMovement)
	mux.HandleFunc("GET /quote", srv.quote)
	mux.HandleFunc("GET /reports/low-stock", srv.lowStock)
	mux.HandleFunc("GET /reports/valuation", srv.valuation)
	mux.HandleFunc("GET /export/movements.csv", srv.exportMovements)
	return withLogging(a, mux)
}
