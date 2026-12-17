package middleware

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/TylerWon/hike-log/backend/src/auth"
	"github.com/TylerWon/hike-log/backend/src/metrics"
	"github.com/gin-gonic/gin"
)

const (
	RateLimit  = 10
	RateWindow = 15 * time.Minute
)

// Routes called by the Kubernetes liveness and readiness probes. These must match the routes registered in
// router.RegisterHealthRoutes. They are excluded from response metrics so frequent probe traffic does not dilute the
// 5xx ratio or inflate request volume.
var probePaths = map[string]struct{}{
	"/health": {},
	"/ready":  {},
}

// Middleware provides reusable middleware for API routes.
type Middleware struct {
	auth        auth.Auth
	metrics     *metrics.Metrics
	rateLimiter *RateLimiter
}

// Creates a new Middleware.
func New(auth auth.Auth, metrics *metrics.Metrics) *Middleware {
	return &Middleware{
		auth:        auth,
		metrics:     metrics,
		rateLimiter: NewRateLimiter(RateLimit, RateWindow),
	}
}

/*
Middleware that checks if a request is by an authenticated user.

Terminates middleware chain with 401 when request is unauthenticated.
*/
func (m *Middleware) RequireAuth(c *gin.Context) {
	ok, _ := m.auth.IsAuthenticated(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": http.StatusText(http.StatusUnauthorized)})
		return
	}

	c.Next()
}

/*
Middleware that rate limits requests by client IP.

Terminates middleware chain with 429 when the limit is exceeded.
*/
func (m *Middleware) RateLimit(c *gin.Context) {
	clientIP := c.ClientIP()
	if !m.rateLimiter.IsAllowed(clientIP) {
		// Returns the Gin route pattern that matched the request. A parameterized route will contain its placeholders.
		// For example, "/user/:id"
		path := c.FullPath()

		slog.Warn("Rate limit exceeded", "client_ip", clientIP, "request_path", path)
		m.metrics.RecordRateLimitExceeded(clientIP, path)

		c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": http.StatusText(http.StatusTooManyRequests)})
		return
	}

	c.Next()
}

/*
Middleware that records the response status code as a Prometheus metric. Health and readiness probe requests are not
recorded. Register this before gin.Recovery() so that panics recovered into 500 responses are counted.
*/
func (m *Middleware) RecordResponseStatus(c *gin.Context) {
	c.Next()

	path := c.FullPath()
	if path == "/health" || path == "/ready" {
		return
	}

	m.metrics.RecordResponse(strconv.Itoa(c.Writer.Status()))
}
