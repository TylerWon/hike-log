package testutils

import (
	"testing"

	"github.com/TylerWon/hike-log/backend/src/auth"
	"github.com/TylerWon/hike-log/backend/src/metrics"
	"github.com/TylerWon/hike-log/backend/src/middleware"
)

// Creates a Middleware to use during testing. Config arguments are optional and can be provided to override default values.
func NewMiddleware(t *testing.T, auth auth.Auth, metrics *metrics.Metrics, frontendURL string) *middleware.Middleware {
	t.Helper()

	testConfig := NewTestConfig()

	if frontendURL != "" {
		testConfig.FrontendURL = frontendURL
	}

	middleware, err := middleware.New(auth, metrics, testConfig.FrontendURL)
	if err != nil {
		t.Fatal("Failed to setup middleware: ", err)
	}

	return middleware
}
