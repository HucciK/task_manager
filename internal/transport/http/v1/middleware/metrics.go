package middleware

import (
	"net/http"
	"task_manager/internal/metrics"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
)

type MetricsMiddleware struct{}

func NewMetricsMiddleware() *MetricsMiddleware {
	return &MetricsMiddleware{}
}

func (a *MetricsMiddleware) Observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		metrics.RequestsCount.Inc()
		defer func() {
			metrics.RequestDuration.With(prometheus.Labels{"http_method": r.Method, "path": chi.RouteContext(r.Context()).RoutePattern()}).Observe(time.Since(t).Seconds())
		}()
		next.ServeHTTP(w, r)
	})
}
