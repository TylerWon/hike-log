package logging_test

import (
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/TylerWon/hike-log/backend/src/middleware"
	"github.com/TylerWon/hike-log/backend/src/testutils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
)

type loggingTestSuite struct {
	suite.Suite
}

func TestLoggingTestSuite(t *testing.T) {
	suite.Run(t, new(loggingTestSuite))
}

func (suite *loggingTestSuite) TestNewCustomLogHandler_AddsRequestIDWhenInContext() {
	// Configures logger to use NewCustomLogHandler
	buf := testutils.CaptureLogs(suite.T())

	requestID := "test"
	logMsg := "message"

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set(middleware.RequestIDKey, requestID)

	slog.InfoContext(c, logMsg)

	lines := testutils.ParseLogs(suite.T(), buf)
	suite.Require().Len(lines, 1)
	suite.Require().Equal(logMsg, lines[0]["msg"])
	suite.Require().Equal(requestID, lines[0]["request_id"])
}

func (suite *loggingTestSuite) TestNewCustomLogHandler_OmitsRequestIDWhenNotInContext() {
	buf := testutils.CaptureLogs(suite.T())

	logMsg := "message"

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	slog.InfoContext(c, logMsg)

	lines := testutils.ParseLogs(suite.T(), buf)
	suite.Require().Len(lines, 1)
	suite.Require().Equal(logMsg, lines[0]["msg"])
	suite.Require().NotContains(lines[0], middleware.RequestIDKey)
}

func (suite *loggingTestSuite) TestNewCustomLogHandler_OmitsRequestIDWhenNoContextIncluded() {
	buf := testutils.CaptureLogs(suite.T())

	logMsg := "message"

	slog.Info(logMsg)

	lines := testutils.ParseLogs(suite.T(), buf)
	suite.Require().Len(lines, 1)
	suite.Require().Equal(logMsg, lines[0]["msg"])
	suite.Require().NotContains(lines[0], middleware.RequestIDKey)
}
