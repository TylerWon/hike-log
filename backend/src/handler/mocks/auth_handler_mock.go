package mocks

import (
	"github.com/gin-gonic/gin"
)

type MockAuthHandler struct {
	CheckAuthMock func(*gin.Context)
	LoginMock     func(*gin.Context)
}

func (m *MockAuthHandler) CheckAuth(c *gin.Context) {
	m.CheckAuthMock(c)
}

func (m *MockAuthHandler) Login(c *gin.Context) {
	m.LoginMock(c)
}
