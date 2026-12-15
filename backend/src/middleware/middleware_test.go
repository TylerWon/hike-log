package middleware_test

import (
	"net/http"
	"testing"

	"github.com/TylerWon/hike-log/backend/src/auth"
	"github.com/TylerWon/hike-log/backend/src/config"
	"github.com/TylerWon/hike-log/backend/src/metrics"
	"github.com/TylerWon/hike-log/backend/src/middleware"
	"github.com/TylerWon/hike-log/backend/src/testutils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
)

type middlewareTestSuite struct {
	suite.Suite
	auth       auth.Auth
	metrics    *metrics.Metrics
	middleware *middleware.Middleware
}

func (suite *middlewareTestSuite) SetupSuite() {
	suite.auth = testutils.NewAuth(suite.T(), config.AuthConfig{})
	suite.metrics = metrics.New()
	suite.middleware = middleware.New(suite.auth, suite.metrics)
}

func TestAuthTestSuite(t *testing.T) {
	suite.Run(t, new(middlewareTestSuite))
}

// Returns the count for the response_count metric for the given response status.
func (suite *middlewareTestSuite) getResponseCount(status string) float64 {
	return testutils.GetCounterValue(
		suite.T(),
		suite.metrics.Registry,
		metrics.ResponseCountMetric,
		map[string]string{metrics.ResponseStatusLabel: status},
	)
}

func (suite *middlewareTestSuite) TestNew_CreatesMiddleware() {
	m := middleware.New(suite.auth, metrics.New())
	suite.Require().NotNil(m)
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
			metrics.RateLimitedExceededCountMetric,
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
	router := gin.New()
	router.Use(suite.middleware.RecordResponseStatus, gin.Recovery())
	router.GET("/ok", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/fail", func(c *gin.Context) { c.Status(http.StatusInternalServerError) })
	router.GET("/panic", func(c *gin.Context) { panic("boom") })

	testutils.SendRequest(suite.T(), router, "GET", "/ok", nil)
	testutils.SendRequest(suite.T(), router, "GET", "/ok", nil)
	testutils.SendRequest(suite.T(), router, "GET", "/missing", nil)
	testutils.SendRequest(suite.T(), router, "GET", "/fail", nil)
	testutils.SendRequest(suite.T(), router, "GET", "/panic", nil) // panic should be counted as a 500

	suite.Require().Equal(2.0, suite.getResponseCount("200"))
	suite.Require().Equal(1.0, suite.getResponseCount("404"))
	suite.Require().Equal(2.0, suite.getResponseCount("500"))
}

func (suite *middlewareTestSuite) TestRecordResponseStatus_DoesNotRecordProbeRequests() {
	router := gin.New()
	router.Use(suite.middleware.RecordResponseStatus)
	router.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/ready", func(c *gin.Context) { c.Status(http.StatusServiceUnavailable) })
	router.GET("/ok", func(c *gin.Context) { c.Status(http.StatusAccepted) })

	testutils.SendRequest(suite.T(), router, "GET", "/health", nil)
	testutils.SendRequest(suite.T(), router, "GET", "/ready", nil)
	testutils.SendRequest(suite.T(), router, "GET", "/ok", nil)

	suite.Require().Equal(0.0, suite.getResponseCount("200"))
	suite.Require().Equal(0.0, suite.getResponseCount("503"))
	suite.Require().Equal(1.0, suite.getResponseCount("202"))
}
