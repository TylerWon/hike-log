package metrics_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/TylerWon/hike-log/backend/src/metrics"
	"github.com/TylerWon/hike-log/backend/src/testutils"
	"github.com/stretchr/testify/suite"
)

type metricsTestSuite struct {
	suite.Suite
	metrics *metrics.Metrics
}

func TestMetricsTestSuite(t *testing.T) {
	suite.Run(t, new(metricsTestSuite))
}

func (suite *metricsTestSuite) SetupTest() {
	suite.metrics = metrics.New()
}

// Returns the count for the rate_limit_exceeded_count metric for the given client IP and request path.
func (suite *metricsTestSuite) getRateLimitedExceededCount(clientIP string, requestPath string) float64 {
	return testutils.GetCounterValue(
		suite.T(),
		suite.metrics.Registry,
		metrics.RateLimitedExceededCountMetric,
		map[string]string{metrics.ClientIPLabel: clientIP, metrics.RequestPathLabel: requestPath},
	)
}

// Returns the count for the response_count metric for the given response status.
func (suite *metricsTestSuite) getResponseCount(responseStatus string) float64 {
	return testutils.GetCounterValue(
		suite.T(),
		suite.metrics.Registry,
		metrics.ResponseCountMetric,
		map[string]string{metrics.ResponseStatusLabel: responseStatus},
	)
}

func (suite *metricsTestSuite) TestNew_CreatesMetrics() {
	m := metrics.New()
	suite.Require().NotNil(m)
}

func (suite *metricsTestSuite) TestNew_CreatesMetricsWithIndependentRegistries() {
	m1 := metrics.New()
	m2 := metrics.New()

	m1.RecordResponse("200")

	m1Count := testutils.GetCounterValue(
		suite.T(),
		m1.Registry,
		metrics.ResponseCountMetric,
		map[string]string{metrics.ResponseStatusLabel: "200"},
	)
	suite.Require().Equal(1.0, m1Count)

	m2Count := testutils.GetCounterValue(
		suite.T(),
		m2.Registry,
		metrics.ResponseCountMetric,
		map[string]string{metrics.ResponseStatusLabel: "200"},
	)
	suite.Require().Equal(0.0, m2Count)
}

func (suite *metricsTestSuite) TestRecordRateLimitExceeded_CountsPerIPAndPath() {
	suite.metrics.RecordRateLimitExceeded("1.1.1.1", "/login")
	suite.metrics.RecordRateLimitExceeded("1.1.1.1", "/login")
	suite.metrics.RecordRateLimitExceeded("2.2.2.2", "/login")
	suite.metrics.RecordRateLimitExceeded("1.1.1.1", "/other")

	suite.Require().Equal(2.0, suite.getRateLimitedExceededCount("1.1.1.1", "/login"))
	suite.Require().Equal(1.0, suite.getRateLimitedExceededCount("2.2.2.2", "/login"))
	suite.Require().Equal(1.0, suite.getRateLimitedExceededCount("1.1.1.1", "/other"))
}

func (suite *metricsTestSuite) TestRecordResponse_CountsPerStatus() {
	suite.metrics.RecordResponse("200")
	suite.metrics.RecordResponse("200")
	suite.metrics.RecordResponse("400")

	suite.Require().Equal(2.0, suite.getResponseCount("200"))
	suite.Require().Equal(1.0, suite.getResponseCount("400"))
}

func (suite *metricsTestSuite) TestCreateRouter_ServesMetrics() {
	suite.metrics.RecordResponse("200")
	router := suite.metrics.CreateRouter()

	res := httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	suite.Require().Equal(http.StatusOK, res.Code)
	// Application custom metrics
	suite.Require().Contains(res.Body.String(), metrics.ResponseCountMetric)
	// Go metrics
	suite.Require().Contains(res.Body.String(), "go_goroutines")
}
