package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthHandler handles the health probe route.
type HealthHandler interface {
	HealthCheck(c *gin.Context)
}

// healthHandlerImpl is an implementation of the HealthHandler interface.
type healthHandlerImpl struct{}

// Creates a new HealthHandler.
func NewHealthHandler() HealthHandler {
	return &healthHandlerImpl{}
}

// Returns a 200 OK for application liveness and readiness checks. Avoids pinging the database so that it can scale to
// zero when idle.
func (h *healthHandlerImpl) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"health": "ok"})
}
