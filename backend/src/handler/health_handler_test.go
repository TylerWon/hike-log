package handler_test

import (
	"net/http"
	"testing"

	"github.com/TylerWon/hike-log/backend/src/handler"
	"github.com/TylerWon/hike-log/backend/src/testutils"
	"github.com/stretchr/testify/suite"
)

type healthHandlerTestSuite struct {
	suite.Suite
}

func TestHealthHandlerTestSuite(t *testing.T) {
	suite.Run(t, new(healthHandlerTestSuite))
}

func (suite *healthHandlerTestSuite) TestNewHealthHandler_CreatesHealthHandler() {
	h := handler.NewHealthHandler()
	suite.Require().NotNil(h)
}

func (suite *healthHandlerTestSuite) TestHealthCheck_Returns200() {
	h := testutils.NewHealthHandler(suite.T())
	router := testutils.NewHealthRouter(suite.T(), h)

	res := testutils.SendRequest(suite.T(), router, http.MethodGet, "/health", nil)

	suite.Require().Equal(http.StatusOK, res.Code)
}
