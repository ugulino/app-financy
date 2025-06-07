package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	HTTPRequestsTotal     *prometheus.CounterVec
	HTTPRequestDuration *prometheus.HistogramVec
	// Add other metrics here if needed, e.g., active connections, account balances (gauge)
)

func InitMetrics() {
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"method", "path", "status_code"},
	)

	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests.",
			Buckets: prometheus.DefBuckets, // Default buckets, or define custom ones
		},
		[]string{"method", "path"},
	)

	// Example of a Gauge (if you want to monitor number of accounts, etc.)
	// ActiveAccounts = promauto.NewGauge(prometheus.GaugeOpts{
	// Name: "active_accounts_total",
	// Help: "Total number of active accounts.",
	// })

	// MustRegister is implicitly handled by promauto for metrics created with it.
	// If you were using prometheus.NewCounterVec directly (without promauto),
	// you would need: prometheus.MustRegister(HTTPRequestsTotal, HTTPRequestDuration)
}
