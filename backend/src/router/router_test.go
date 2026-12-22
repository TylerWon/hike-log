package router_test

import (
	"testing"

	"github.com/TylerWon/hike-log/backend/src/handler"
	"github.com/TylerWon/hike-log/backend/src/middleware"
	"github.com/TylerWon/hike-log/backend/src/router"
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

func (suite *routerTestSuite) TestNew_ReturnsErrorWhenHandlerIsNil() {
	m := &middleware.Middleware{}
	r, err := router.New(nil, m)
	suite.Require().Nil(r)
	suite.Require().Error(err)
}

func (suite *routerTestSuite) TestNew_ReturnsErrorWhenMiddlewareIsNil() {
	h := &handler.Handler{}
	r, err := router.New(h, nil)
	suite.Require().Nil(r)
	suite.Require().Error(err)
}

func (suite *routerTestSuite) TestNew_CreatesRouter() {
	h := &handler.Handler{}
	m := &middleware.Middleware{}
	r, err := router.New(h, m)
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

// func (suite *routerTestSuite) TestRouterMiddleware_AssignsRequestID() {

// }

// func (suite *routerTestSuite) TestRouterMiddleware_RecordsResponseStatus() {
// 	metricsObj := metrics.New()
// 	middlewareObj := testutils.NewMiddleware(suite.T(), nil, metricsObj, "http://localhost:5173")
// 	r, err := router.New(&handler.Handler{}, middlewareObj)
// 	suite.Require().NotNil(r)
// 	suite.Require().NoError(err)

// 	testutils.SendRequest(suite.T(), r, "GET", "/does-not-exist", nil)

// 	metricCount := testutils.GetCounterValue(
// 		suite.T(),
// 		metricsObj.Registry,
// 		metrics.ResponseTotalMetric,
// 		map[string]string{metrics.ResponseStatusLabel: "404"},
// 	)
// 	suite.Require().Equal(1.0, metricCount)
// }

// func (suite *routerTestSuite) TestRouterMiddleware_LogsRequest() {
// 	buf := testutils.CaptureLogs(suite.T())

// 	h := &handler.Handler{}
// 	m := &middleware.Middleware{}
// 	r, err := router.New(h, m, "http://localhost:5173")
// 	suite.Require().NoError(err)
// 	suite.Require().NotNil(r)

// 	testutils.SendRequest(suite.T(), r, "GET", "/hikes", nil)

// 	lines := testutils.ParseLogs(suite.T(), buf)
// 	suite.Require().Len(lines, 1)
// 	line := lines[0]
// 	suite.Require().Equal("Request handled", line["msg"])
// 	suite.Require().Equal("INFO", line["level"])
// 	suite.Require().Equal("GET", line["method"])
// 	suite.Require().Equal("/hikes", line["path"])
// 	suite.Require().Equal(float64(http.StatusOK), line["status"])
// 	suite.Require().Greater(line["response_bytes"], 0)
// 	suite.Require().Contains(line, "latency_ms")
// 	suite.Require().NotEmpty(line[middleware.RequestIDKey])
// }

// func (suite *routerTestSuite) TestRouterMiddleware_RecoversFromPanic() {
// 	buf := testutils.CaptureLogs(suite.T())
// 	router := testutils.NewTestRouter(
// 		suite.T(),
// 		gin.CustomRecovery(suite.middleware.RecoveryHandler),
// 	)

// 	res := testutils.SendRequest(suite.T(), router, "GET", "/panic", nil)

// 	suite.Require().Equal(http.StatusInternalServerError, res.Code)
// 	lines := testutils.ParseLogs(suite.T(), buf)
// 	suite.Require().Len(lines, 1)
// 	suite.Require().Equal("Panic recovered", lines[0]["msg"])
// 	suite.Require().Equal("ERROR", lines[0]["level"])
// 	suite.Require().Equal("boom", lines[0]["panic"])
// 	suite.Require().NotEmpty(lines[0]["stack"])
// 	suite.Require().Equal(float64(http.StatusInternalServerError), lines[1]["status"])
// }
