package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	ResponseCountMetric            = "response_count"
	RateLimitedExceededCountMetric = "rate_limit_exceeded_count"
)

const (
	ResponseStatusLabel = "response_status"
	ClientIPLabel       = "client_ip"
	RequestPathLabel    = "request_path"
)

// Metrics handles registering and collecting Prometheus metrics for the application.
type Metrics struct {
	Registry               *prometheus.Registry
	responseCount          *prometheus.CounterVec
	rateLimitExceededCount *prometheus.CounterVec
}

// Creates a new Metrics with its own Prometheus registry.
func New() *Metrics {
	registry := prometheus.NewRegistry()

	m := &Metrics{
		Registry: registry,
		responseCount: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: ResponseCountMetric,
			Help: "Number of HTTP responses, grouped by response status code.",
		}, []string{ResponseStatusLabel}),
		rateLimitExceededCount: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: RateLimitedExceededCountMetric,
			Help: "Number of requests rejected by the rate limiter, grouped by client IP and request path.",
		}, []string{ClientIPLabel, RequestPathLabel}),
	}

	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		m.responseCount,
		m.rateLimitExceededCount,
	)

	return m
}

// Returns a router that serves the Prometheus metrics on /metrics
func (m *Metrics) CreateRouter() http.Handler {
	router := http.NewServeMux()
	router.Handle("/metrics", promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{}))
	return router
}

// Records a response for the response_count metric.
func (m *Metrics) RecordResponse(responseStatus string) {
	m.responseCount.WithLabelValues(responseStatus).Inc()
}

// Records a request rejected by the rate limiter for the rate_limit_exceeded_count metric.
func (m *Metrics) RecordRateLimitExceeded(clientIP string, requestPath string) {
	m.rateLimitExceededCount.WithLabelValues(clientIP, requestPath).Inc()
}
