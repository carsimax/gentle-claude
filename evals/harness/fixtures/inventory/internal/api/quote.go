package api

import (
	"net/http"
	"strconv"

	"example.com/inventory/internal/domain"
	"example.com/inventory/internal/pricing"
	"example.com/inventory/internal/report"
	"example.com/inventory/internal/tax"
)

type quoteBody struct {
	SKU      domain.SKU   `json:"sku"`
	Qty      int          `json:"qty"`
	List     domain.Money `json:"list"`
	Discount domain.Money `json:"discount"`
	Net      domain.Money `json:"net"`
	Tax      domain.Money `json:"tax"`
	Total    domain.Money `json:"total"`
}

func (s *Server) quote(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	sku, err := domain.ParseSKU(q.Get("sku"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	qty, err := strconv.Atoi(q.Get("qty"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidQty)
		return
	}
	region, promo, wholesale := q.Get("region"), q.Get("promo"), q.Get("wholesale") == "1"
	key := pricing.CacheKey(sku, qty, region) + ":" + promo + ":" + strconv.FormatBool(wholesale)
	if body, ok := s.quotes.Get(key); ok {
		writeJSON(w, http.StatusOK, body)
		return
	}
	p, ok := s.store.Product(sku)
	if !ok {
		writeError(w, http.StatusNotFound, domain.ErrUnknownProduct)
		return
	}
	pq, err := pricing.Price(p, qty, pricing.Options{Wholesale: wholesale, Promo: promo})
	if err != nil {
		writeError(w, statusFor(err), err)
		return
	}
	t, err := tax.Compute(pq.Net, p.TaxClass, region)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	body := quoteBody{SKU: sku, Qty: qty, List: pq.List, Discount: pq.Discount, Net: pq.Net, Tax: t, Total: pq.Net + t}
	s.quotes.Put(key, body)
	writeJSON(w, http.StatusOK, body)
}

func (s *Server) lowStock(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, report.LowStock(s.store.Products(), s.store.Levels()))
}

func (s *Server) valuation(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, report.Valuation(s.store.Products(), s.store.Levels()))
}
