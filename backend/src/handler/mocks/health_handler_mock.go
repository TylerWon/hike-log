package mocks

import (
	"github.com/gin-gonic/gin"
)

type MockHealthHandler struct {
	HealthCheckMock func(*gin.Context)
}

func (m *MockHealthHandler) HealthCheck(c *gin.Context) {
	m.HealthCheckMock(c)
}
