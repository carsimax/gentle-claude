package api

import (
	"net/http"
	"strconv"

	"example.com/inventory/internal/audit"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// withLogging records every request in the audit log.
func withLogging(a *audit.Log, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		a.Record("http.request", map[string]string{
			"method": r.Method, "path": r.URL.Path, "status": strconv.Itoa(sw.status),
		})
	})
}
