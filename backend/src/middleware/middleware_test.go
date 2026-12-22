package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TylerWon/hike-log/backend/src/auth"
	"github.com/TylerWon/hike-log/backend/src/config"
	"github.com/TylerWon/hike-log/backend/src/metrics"
	"github.com/TylerWon/hike-log/backend/src/middleware"
	"github.com/TylerWon/hike-log/backend/src/testutils"
	"github.com/stretchr/testify/suite"
)

type middlewareTestSuite struct {
	suite.Suite
	auth        auth.Auth
	frontendURL string
	metrics     *metrics.Metrics
	middleware  *middleware.Middleware
}

func TestMiddlewareTestSuite(t *testing.T) {
	suite.Run(t, new(middlewareTestSuite))
}

func (suite *middlewareTestSuite) SetupTest() {
	suite.frontendURL = "http://localhost:5173"
	suite.auth = testutils.NewAuth(suite.T(), config.AuthConfig{})
	suite.metrics = metrics.New()
	suite.middleware = testutils.NewMiddleware(suite.T(), suite.auth, suite.metrics, suite.frontendURL)
}

// Returns the count for the response_total metric for the given response status.
func (suite *middlewareTestSuite) getResponseCount(status string) float64 {
	return testutils.GetCounterValue(
		suite.T(),
		suite.metrics.Registry,
		metrics.ResponseTotalMetric,
		map[string]string{metrics.ResponseStatusLabel: status},
	)
}

func (suite *middlewareTestSuite) TestNew_ReturnsErrorWhenFrontendURLIsEmpty() {
	m, err := middleware.New(suite.auth, metrics.New(), "")
	suite.Require().Nil(m)
	suite.Require().Error(err)
}

func (suite *middlewareTestSuite) TestNew_ReturnsErrorWhenMetricsIsNil() {
	m, err := middleware.New(suite.auth, nil, suite.frontendURL)
	suite.Require().Nil(m)
	suite.Require().Error(err)
}

func (suite *middlewareTestSuite) TestNew_CreatesMiddleware() {
	m, err := middleware.New(suite.auth, metrics.New(), suite.frontendURL)
	suite.Require().NotNil(m)
	suite.Require().NoError(err)
}

func (suite *middlewareTestSuite) TestAssignRequestID_GeneratesIDAndSetsResponseHeader() {
	c := testutils.NewGinContext(suite.T(), nil)

	suite.middleware.AssignRequestID(c)

	suite.Require().NotEmpty(c.GetString(middleware.RequestIDKey))
	suite.Require().NotEmpty(c.Writer.Header().Get(middleware.RequestIDHeader))
}

func (suite *middlewareTestSuite) TestCORS_SetsHeadersForFrontendOrigin() {
	router := testutils.NewTestRouter(suite.T(), suite.middleware.CORS)

	req := httptest.NewRequest("GET", "/ok", nil)
	req.Header.Set("Origin", suite.frontendURL)
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	suite.Require().Equal(http.StatusOK, res.Code)
	suite.Require().Equal(suite.frontendURL, res.Header().Get("Access-Control-Allow-Origin"))
	suite.Require().Equal("true", res.Header().Get("Access-Control-Allow-Credentials"))
}

func (suite *middlewareTestSuite) TestCORS_DoesNotSetHeadersForOtherOrigin() {
	router := testutils.NewTestRouter(suite.T(), suite.middleware.CORS)

	req := httptest.NewRequest("GET", "/ok", nil)
	req.Header.Set("Origin", "http://test.com")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	suite.Require().Equal(http.StatusForbidden, res.Code)
	suite.Require().Empty(res.Header().Get("Access-Control-Allow-Origin"))
}

func (suite *middlewareTestSuite) TestCORS_HandlesPreflightRequest() {
	router := testutils.NewTestRouter(suite.T(), suite.middleware.CORS)

	req := httptest.NewRequest("OPTIONS", "/ok", nil)
	req.Header.Set("Origin", suite.frontendURL)
	req.Header.Set("Access-Control-Request-Method", "GET")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	suite.Require().Equal(http.StatusNoContent, res.Code)
	suite.Require().Equal(suite.frontendURL, res.Header().Get("Access-Control-Allow-Origin"))
	suite.Require().Equal("true", res.Header().Get("Access-Control-Allow-Credentials"))
	suite.Require().Contains(res.Header().Get("Access-Control-Allow-Methods"), "GET")
}

func (suite *middlewareTestSuite) TestLogRequest_DoesNotLogProbeRequests() {
	buf := testutils.CaptureLogs(suite.T())
	// Use a router for LogRequest tests as it uses context.FullPath() which only returns a value when a router has a
	// matched route
	router := testutils.NewTestRouter(suite.T(), suite.middleware.LogRequest)

	testutils.SendRequest(suite.T(), router, "GET", "/health", nil)
	testutils.SendRequest(suite.T(), router, "GET", "/ready", nil)

	suite.Require().Empty(strings.TrimSpace(buf.String()))
}

func (suite *middlewareTestSuite) TestLogRequest_LogsRequest() {
	buf := testutils.CaptureLogs(suite.T())
	router := testutils.NewTestRouter(suite.T(), suite.middleware.LogRequest)

	testutils.SendRequest(suite.T(), router, "GET", "/ok", nil)

	lines := testutils.ParseLogs(suite.T(), buf)
	suite.Require().Len(lines, 1)
	line := lines[0]
	suite.Require().Equal("Request handled", line["msg"])
	suite.Require().Equal("INFO", line["level"])
	suite.Require().Equal("GET", line["method"])
	suite.Require().Equal("/ok", line["path"])
	suite.Require().Equal(float64(http.StatusOK), line["status"])
	suite.Require().Equal(float64(0), line["response_bytes"]) // nothing written to the response body
	suite.Require().Contains(line, "latency_ms")
}

func (suite *middlewareTestSuite) TestLogRequest_LogsFixedPathForUnmatchedRoutes() {
	buf := testutils.CaptureLogs(suite.T())
	router := testutils.NewTestRouter(suite.T(), suite.middleware.LogRequest)

	testutils.SendRequest(suite.T(), router, "GET", "/notfound", nil)

	lines := testutils.ParseLogs(suite.T(), buf)
	suite.Require().Len(lines, 1)
	suite.Require().Equal("unmatched", lines[0]["path"])
}

func (suite *middlewareTestSuite) TestLogRequest_SetsLogLevelByResponseStatus() {
	buf := testutils.CaptureLogs(suite.T())
	router := testutils.NewTestRouter(suite.T(), suite.middleware.LogRequest)

	testutils.SendRequest(suite.T(), router, "GET", "/ok", nil)   // INFO level
	testutils.SendRequest(suite.T(), router, "GET", "/bad", nil)  // WARN level
	testutils.SendRequest(suite.T(), router, "GET", "/fail", nil) // ERROR level

	lines := testutils.ParseLogs(suite.T(), buf)
	suite.Require().Len(lines, 3)
	suite.Require().Equal("INFO", lines[0]["level"])
	suite.Require().Equal("WARN", lines[1]["level"])
	suite.Require().Equal("ERROR", lines[2]["level"])
}

func (suite *middlewareTestSuite) TestRateLimit_AllowsWhenUnderLimitDisallowsWhenOverLimit() {
	metricLabels := map[string]string{metrics.ClientIPLabel: "1.2.3.4", metrics.RequestPathLabel: ""}

	for i := range middleware.RateLimit + 5 {
		c := testutils.NewGinContext(suite.T(), nil)
		c.Request.RemoteAddr = "1.2.3.4:12345"

		suite.middleware.RateLimit(c)

		res := c.Writer
		metricCount := testutils.GetCounterValue(
			suite.T(),
			suite.metrics.Registry,
			metrics.RateLimitExceededTotalMetric,
			metricLabels,
		)

		if i < middleware.RateLimit {
			suite.Require().False(c.IsAborted())
			suite.Require().Equal(0.0, metricCount)
		} else {
			suite.Require().Equal(http.StatusTooManyRequests, res.Status())
			suite.Require().True(c.IsAborted())
			suite.Require().Equal(float64((i%middleware.RateLimit)+1), metricCount)
		}
	}
}

func (suite *middlewareTestSuite) TestRecordResponseStatus_RecordsMetric() {
	// Use a router for RecordResponseStatus tests as it uses context.FullPath() which only returns a value when a
	// router has a matched route
	router := testutils.NewTestRouter(suite.T(), suite.middleware.RecordResponseStatus)

	testutils.SendRequest(suite.T(), router, "GET", "/ok", nil)
	testutils.SendRequest(suite.T(), router, "GET", "/ok", nil)
	testutils.SendRequest(suite.T(), router, "GET", "/notfound", nil)
	testutils.SendRequest(suite.T(), router, "GET", "/fail", nil)

	suite.Require().Equal(2.0, suite.getResponseCount("200"))
	suite.Require().Equal(1.0, suite.getResponseCount("404"))
	suite.Require().Equal(1.0, suite.getResponseCount("500"))
}

func (suite *middlewareTestSuite) TestRecordResponseStatus_DoesNotRecordProbeResponses() {
	router := testutils.NewTestRouter(suite.T(), suite.middleware.RecordResponseStatus)

	testutils.SendRequest(suite.T(), router, "GET", "/health", nil)
	testutils.SendRequest(suite.T(), router, "GET", "/ready", nil)
	testutils.SendRequest(suite.T(), router, "GET", "/notfound", nil)

	suite.Require().Equal(0.0, suite.getResponseCount("200"))
	suite.Require().Equal(1.0, suite.getResponseCount("404"))
}

func (suite *middlewareTestSuite) TestRecovery_Returns500AndLogsError() {
	buf := testutils.CaptureLogs(suite.T())
	// Use a router for Recovery tests as it is only triggered when a later handler panics
	router := testutils.NewTestRouter(suite.T(), suite.middleware.Recovery)

	res := testutils.SendRequest(suite.T(), router, "GET", "/panic", nil)

	suite.Require().Equal(http.StatusInternalServerError, res.Code)

	lines := testutils.ParseLogs(suite.T(), buf)
	suite.Require().Len(lines, 1)
	suite.Require().Equal("Panic recovered", lines[0]["msg"])
	suite.Require().Equal("ERROR", lines[0]["level"])
	suite.Require().Equal("boom", lines[0]["panic"])
	suite.Require().NotEmpty(lines[0]["stack"])
}

func (suite *middlewareTestSuite) TestRequireAuth_Returns401AndAbortsWhenUnauthenticated() {
	c := testutils.NewGinContext(suite.T(), nil) // Missing session cookie

	suite.middleware.RequireAuth(c)

	res := c.Writer
	suite.Require().Equal(http.StatusUnauthorized, res.Status())
	suite.Require().True(c.IsAborted())
}

func (suite *middlewareTestSuite) TestRequireAuth_PassesWhenAuthenticated() {
	c := testutils.NewGinContext(suite.T(), testutils.CreateSessionCookie(suite.T(), suite.auth))

	suite.middleware.RequireAuth(c)

	suite.Require().False(c.IsAborted())
}
