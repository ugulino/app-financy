package http

import (
	"financial-control/internal/adapters/metrics" // Ensure this path is correct
	"financial-control/internal/core/services"   // Ensure this path is correct
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// AccountHandler struct and its NewAccountHandler constructor are in handlers.go

// responseWriterWrapper helps capture the status code for metrics
type responseWriterWrapper struct {
	http.ResponseWriter
	statusCode int
}

func NewResponseWriterWrapper(w http.ResponseWriter) *responseWriterWrapper {
	return &responseWriterWrapper{w, http.StatusOK} // Default to 200 OK
}

func (rww *responseWriterWrapper) WriteHeader(statusCode int) {
	rww.statusCode = statusCode
	rww.ResponseWriter.WriteHeader(statusCode)
}

// MetricsMiddleware is the middleware to capture HTTP metrics
func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()
		wrappedWriter := NewResponseWriterWrapper(w)

		// Serve the actual request using the wrapped writer
		next.ServeHTTP(wrappedWriter, r)

		duration := time.Since(startTime)

		// Get the path template for consistent labeling
		path := r.URL.Path // Fallback
		route := mux.CurrentRoute(r)
		if route != nil {
			tpl, err := route.GetPathTemplate()
			if err == nil && tpl != "" {
				path = tpl
			}
		}

		statusCode := wrappedWriter.statusCode
		// Ensure metrics are initialized before trying to use them
		if metrics.HTTPRequestsTotal != nil {
			metrics.HTTPRequestsTotal.WithLabelValues(r.Method, path, strconv.Itoa(statusCode)).Inc()
		}
		if metrics.HTTPRequestDuration != nil {
			metrics.HTTPRequestDuration.WithLabelValues(r.Method, path).Observe(duration.Seconds())
		}
	})
}

func NewRouter(accountService *services.AccountServiceImpl) *mux.Router {
	accountHandler := NewAccountHandler(accountService) // NewAccountHandler is in handlers.go
	router := mux.NewRouter()

	// Apply MetricsMiddleware globally to all routes
	router.Use(MetricsMiddleware)

	// API routes
	router.HandleFunc("/accounts", accountHandler.CreateAccountHandler).Methods(http.MethodPost)
	router.HandleFunc("/accounts/{id}/transactions", accountHandler.PostTransactionHandler).Methods(http.MethodPost)
	router.HandleFunc("/transfers", accountHandler.TransferFundsHandler).Methods(http.MethodPost)
	router.HandleFunc("/accounts/{id}/statement", accountHandler.GetAccountStatementHandler).Methods(http.MethodGet)
	router.HandleFunc("/accounts/{id}/statement/csv", accountHandler.GetAccountStatementCSVHandler).Methods(http.MethodGet)
	router.HandleFunc("/statements/consolidated", accountHandler.GetConsolidatedStatementHandler).Methods(http.MethodGet)
	router.HandleFunc("/statements/consolidated/csv", accountHandler.GetConsolidatedStatementCSVHandler).Methods(http.MethodGet)

	// Metrics endpoint
	// This needs to be registered with the plain http.Handle because promhttp.Handler() is an http.Handler, not a mux specific handler.
	// However, mux.Handle also works fine.
	router.Handle("/metrics", promhttp.Handler()).Methods(http.MethodGet)

	return router
}
