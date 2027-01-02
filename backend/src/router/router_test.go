package router_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/TylerWon/hike-log/backend/src/auth"
	"github.com/TylerWon/hike-log/backend/src/config"
	"github.com/TylerWon/hike-log/backend/src/handler"
	handlerMocks "github.com/TylerWon/hike-log/backend/src/handler/mocks"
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
	h := testutils.NewHandler(suite.T(), nil, nil, nil, nil)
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
	suite.Require().Contains(paths, "HEAD /health")
}

type routerMiddlewareTestSuite struct {
	suite.Suite
	auth        auth.Auth
	frontendURL string
	metrics     *metrics.Metrics
	router      *gin.Engine
}

func TestRouterMiddlewareTestSuite(t *testing.T) {
	suite.Run(t, new(routerMiddlewareTestSuite))
}

func (suite *routerMiddlewareTestSuite) SetupTest() {
	gin.SetMode(gin.TestMode)

	mockHikesHandler := &handlerMocks.MockHikesHandler{
		// Mock GET /api/v1/hikes route
		ListHikesMock: func(ctx *gin.Context) { ctx.Status(200) },
		// Mock POST /api/v1/hikes route
		CreateHikeMock: func(ctx *gin.Context) { panic("boom") },
	}
	handler := testutils.NewHandler(suite.T(), nil, nil, mockHikesHandler, nil)

	suite.auth = testutils.NewAuth(suite.T(), config.AuthConfig{})
	suite.metrics = metrics.New()
	suite.frontendURL = "http://localhost:5173"
	middleware := testutils.NewMiddleware(
		suite.T(),
		suite.auth,
		suite.metrics,
		suite.frontendURL,
	)

	r, err := router.New(handler, middleware)
	suite.Require().NoError(err)
	suite.Require().NotNil(r)

	suite.router = r
}

func (suite *routerMiddlewareTestSuite) TestRouterMiddleware_AssignsRequestID() {
	res := testutils.SendRequest(suite.T(), suite.router, "GET", "/api/v1/hikes", nil)
	suite.Require().NotEmpty(res.Header().Get(middleware.RequestIDHeader))
}

func (suite *routerMiddlewareTestSuite) TestRouterMiddleware_SetsCORSHeadersForFrontendOrigin() {
	req := httptest.NewRequest("GET", "/api/v1/hikes", nil)
	req.Header.Set("Origin", suite.frontendURL)
	res := httptest.NewRecorder()
	suite.router.ServeHTTP(res, req)

	suite.Require().Equal(http.StatusOK, res.Code)
	suite.Require().Equal(suite.frontendURL, res.Header().Get("Access-Control-Allow-Origin"))
	suite.Require().Equal("true", res.Header().Get("Access-Control-Allow-Credentials"))
}

func (suite *routerMiddlewareTestSuite) TestRouterMiddleware_LogsRequest() {
	buf := testutils.CaptureLogs(suite.T())

	res := testutils.SendRequest(suite.T(), suite.router, "GET", "/api/v1/hikes", nil)

	suite.Require().Equal(http.StatusOK, res.Code)

	lines := testutils.ParseLogs(suite.T(), buf)
	suite.Require().Len(lines, 1)
	line := lines[0]
	suite.Require().Equal("Request handled", line["msg"])
	suite.Require().Equal("INFO", line["level"])
	suite.Require().Equal("GET", line["method"])
	suite.Require().Equal("/api/v1/hikes", line["path"])
	suite.Require().Equal(float64(http.StatusOK), line["status"])
	suite.Require().Equal(0.0, line["response_bytes"])
	suite.Require().Contains(line, "latency_ms")
	suite.Require().NotEmpty(line[middleware.RequestIDKey])
}

func (suite *routerMiddlewareTestSuite) TestRouterMiddleware_RecordsResponseStatus() {
	res := testutils.SendRequest(suite.T(), suite.router, "GET", "/notfound", nil)

	suite.Require().Equal(http.StatusNotFound, res.Code)

	metricCount := testutils.GetCounterValue(
		suite.T(),
		suite.metrics.Registry,
		metrics.ResponseTotalMetric,
		map[string]string{metrics.ResponseStatusLabel: "404"},
	)
	suite.Require().Equal(1.0, metricCount)
}

func (suite *routerMiddlewareTestSuite) TestRouterMiddleware_RecoversFromPanic() {
	buf := testutils.CaptureLogs(suite.T())

	res := testutils.SendRequest(
		suite.T(),
		suite.router,
		"POST",
		"/api/v1/hikes",
		nil,
		testutils.CreateSessionCookie(suite.T(), suite.auth),
	)

	suite.Require().Equal(http.StatusInternalServerError, res.Code)

	lines := testutils.ParseLogs(suite.T(), buf)
	suite.Require().Len(lines, 2)
	suite.Require().Equal("Panic recovered", lines[0]["msg"])
	suite.Require().Equal("ERROR", lines[0]["level"])
	suite.Require().Equal("boom", lines[0]["panic"])
	suite.Require().NotEmpty(lines[0]["stack"])
	suite.Require().Equal(float64(http.StatusInternalServerError), lines[1]["status"])
}
