package router_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/TylerWon/hike-log/backend/src/handler"
	"github.com/TylerWon/hike-log/backend/src/metrics"
	"github.com/TylerWon/hike-log/backend/src/middleware"
	"github.com/TylerWon/hike-log/backend/src/router"
	"github.com/TylerWon/hike-log/backend/src/testutils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
)

type routerTestSuite struct {
	suite.Suite
}

func TestRouterTestSuite(t *testing.T) {
	suite.Run(t, new(routerTestSuite))
}

func (suite *routerTestSuite) SetupSuite() {
	gin.SetMode(gin.TestMode)
}

func (suite *routerTestSuite) TestNew_ReturnsErrorWhenFrontendURLIsEmpty() {
	h := &handler.Handler{}
	m := &middleware.Middleware{}
	r, err := router.New(h, m, "")
	suite.Require().Error(err)
	suite.Require().Nil(r)
}

func (suite *routerTestSuite) TestNew_CreatesRouter() {
	h := &handler.Handler{}
	m := &middleware.Middleware{}
	r, err := router.New(h, m, "http://localhost:5173")
	suite.Require().NoError(err)
	suite.Require().NotNil(r)

	var paths []string
	for _, route := range r.Routes() {
		paths = append(paths, route.Method+" "+route.Path)
	}

	// auth
	suite.Require().Contains(paths, "POST /api/v1/auth")
	suite.Require().Contains(paths, "GET /api/v1/auth")

	// hikes
	suite.Require().Contains(paths, "GET /api/v1/hikes")
	suite.Require().Contains(paths, "POST /api/v1/hikes")
	suite.Require().Contains(paths, "DELETE /api/v1/hikes/:hikeId")
	suite.Require().Contains(paths, "PUT /api/v1/hikes/:hikeId")
	suite.Require().Contains(paths, "POST /api/v1/hikes/:hikeId/photos")
	suite.Require().Contains(paths, "POST /api/v1/hikes/:hikeId/photos/presigned-urls")

	// photos
	suite.Require().Contains(paths, "DELETE /api/v1/photos/:photoId")
	suite.Require().Contains(paths, "PUT /api/v1/photos/:photoId")

	// health
	suite.Require().Contains(paths, "GET /health")
	suite.Require().Contains(paths, "GET /ready")
}

func (suite *routerTestSuite) TestRecordsMetricForResponse() {
	metricsObj := metrics.New()
	middlewareObj := middleware.New(nil, metricsObj)
	r, err := router.New(&handler.Handler{}, middlewareObj, "http://localhost:5173")
	suite.Require().NoError(err)

	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/does-not-exist", nil))

	metricCount := testutils.GetCounterValue(
		suite.T(),
		metricsObj.Registry,
		metrics.ResponseCountMetric,
		map[string]string{metrics.ResponseStatusLabel: "404"},
	)
	suite.Require().Equal(1.0, metricCount)
}
