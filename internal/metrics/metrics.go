package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	RequestsCount = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "requests",
		Name:      "count",
		Help:      "requests count",
	})

	RequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "requests",
		Name:      "duration",
		Help:      "requests duration",
		Buckets:   []float64{0.005, 0.01, 0.015, 0.02, 0.03, 0.05, 0.075, 0.1, 0.15, 0.2, 0.3, 0.5, 0.75, 1, 1.25, 1.5, 1.75, 2, 3, 5},
	}, []string{"http_method", "path"})

	RequestErrors = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "requests",
		Name:      "errors",
		Help:      "errors count",
	}, []string{"http_method", "path"})
)

func NewPrometheusHandler() http.Handler {
	return promhttp.Handler()
}
