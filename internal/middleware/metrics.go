package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)

	subscriptionsCreated = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "subscriptions_created_total",
			Help: "Total number of subscriptions created",
		},
	)

	subscriptionsDeleted = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "subscriptions_deleted_total",
			Help: "Total number of subscriptions deleted",
		},
	)

	totalCostQueries = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "total_cost_queries_total",
			Help: "Total number of total cost queries",
		},
	)
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Metrics middleware collects HTTP metrics
func Metrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap response writer to capture status code
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Call next handler
		next.ServeHTTP(rw, r)

		// Record metrics
		duration := time.Since(start).Seconds()
		status := strconv.Itoa(rw.statusCode)

		httpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, status).Inc()
		httpRequestDuration.WithLabelValues(r.Method, r.URL.Path, status).Observe(duration)
	})
}

// RecordSubscriptionCreated increments the subscriptions created counter
func RecordSubscriptionCreated() {
	subscriptionsCreated.Inc()
}

// RecordSubscriptionDeleted increments the subscriptions deleted counter
func RecordSubscriptionDeleted() {
	subscriptionsDeleted.Inc()
}

// RecordTotalCostQuery increments the total cost queries counter
func RecordTotalCostQuery() {
	totalCostQueries.Inc()
}
