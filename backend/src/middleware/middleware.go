package middleware

import (
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strconv"
	"time"

	"github.com/TylerWon/hike-log/backend/src/auth"
	"github.com/TylerWon/hike-log/backend/src/metrics"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	RateLimit  = 10
	RateWindow = 15 * time.Minute
)

const (
	RequestIDHeader = "X-Request-ID"
	RequestIDKey    = "request_id"
)

// A map for quick look-ups of liveness and readiness probe paths.
var probePaths = map[string]struct{}{
	"/health": {},
	"/ready":  {},
}

// Middleware provides reusable middleware for API routes.
type Middleware struct {
	auth               auth.Auth
	metrics            *metrics.Metrics
	rateLimiter        *RateLimiter
	corsMiddleware     gin.HandlerFunc
	recoveryMiddleware gin.HandlerFunc
}

// Creates a new Middleware.
func New(auth auth.Auth, metrics *metrics.Metrics, frontendURL string) (*Middleware, error) {
	if auth == nil {
		return nil, errors.New("auth is nil")
	} else if metrics == nil {
		return nil, errors.New("metrics is nil")
	} else if frontendURL == "" {
		return nil, errors.New("frontendURL is empty")
	}

	return &Middleware{
		auth:        auth,
		metrics:     metrics,
		rateLimiter: NewRateLimiter(RateLimit, RateWindow),
		// Create CORS and recovery middleware once instead of on every request
		corsMiddleware:     createCORSMiddleware(frontendURL),
		recoveryMiddleware: createRecoveryMiddleware(),
	}, nil
}

/*
Creates the CORS middleware.

Allows all HTTP methods and credentials to be exchanged (for cookie session authentication) for the given frontendURL.
*/
func createCORSMiddleware(frontendURL string) gin.HandlerFunc {
	cfg := cors.DefaultConfig()

	// Allow frontend to access API
	cfg.AllowOrigins = []string{frontendURL}
	// Allow frontend to pass session cookie for auth
	cfg.AllowCredentials = true

	return cors.New(cfg)
}

/*
Creates the Recovery middleware.

The middleware replicates gin.Recovery()'s behavior but ensures logs are outputted in JSON format and gin does not dump
to stderr.
*/
func createRecoveryMiddleware() gin.HandlerFunc {
	handler := func(c *gin.Context, err any) {
		slog.ErrorContext(c, "Panic recovered", "panic", err, "stack", string(debug.Stack()))
		c.AbortWithStatus(http.StatusInternalServerError)
	}

	return gin.CustomRecoveryWithWriter(nil, handler)
}

/*
Middleware that assigns an ID to each request.

The ID is stored in the Gin context and returned in the X-Request-ID response header.
*/
func (m *Middleware) AssignRequestID(c *gin.Context) {
	id := uuid.NewString()

	c.Set(RequestIDKey, id)
	c.Header(RequestIDHeader, id)

	c.Next()
}

/*
Middleware that handles Cross-Origin Resource Sharing (CORS) with the frontend.
*/
func (m *Middleware) CORS(c *gin.Context) {
	m.corsMiddleware(c)
}

/*
Middleware that logs one structured line for every completed request.

Logs the method, path pattern, status, latency and response size. Health and readiness probe requests are not logged.
Register this after Middleware.AssignRequestID() so the line includes the request ID, and before Middleware.Recovery()
so panics recovered into 500 responses are logged with status 500.
*/
func (m *Middleware) LogRequest(c *gin.Context) {
	start := time.Now()

	c.Next()

	path := c.FullPath()
	if _, ok := probePaths[path]; ok {
		return
	}
	// FullPath() is empty when no route matched (ex. a 404). Use a fixed value so these requests can be found in the
	// logs.
	if path == "" {
		path = "unmatched"
	}

	status := c.Writer.Status()
	level := slog.LevelInfo
	if status >= http.StatusInternalServerError {
		level = slog.LevelError
	} else if status >= http.StatusBadRequest {
		level = slog.LevelWarn
	}

	slog.LogAttrs(
		c,
		level,
		"Request handled",
		slog.String("method", c.Request.Method),
		slog.String("path", path),
		slog.Int("status", status),
		slog.Int64("latency_ms", time.Since(start).Milliseconds()),
		// Size() is -1 when nothing was written to the response body
		slog.Int("response_bytes", max(c.Writer.Size(), 0)),
	)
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
Middleware that records the response status code as a Prometheus metric.

Health and readiness probe requests are not recorded to avoid inflating request volume. Register this before
Middleware.Recovery() so that panics recovered into 500 responses are counted.
*/
func (m *Middleware) RecordResponseStatus(c *gin.Context) {
	c.Next()

	path := c.FullPath()
	if _, ok := probePaths[path]; ok {
		return
	}

	m.metrics.RecordResponse(strconv.Itoa(c.Writer.Status()))
}

/*
Middleware that recovers from panics and responds with 500.
*/
func (m *Middleware) Recovery(c *gin.Context) {
	m.recoveryMiddleware(c)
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
