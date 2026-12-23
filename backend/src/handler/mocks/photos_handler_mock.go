package mocks

import (
	"github.com/gin-gonic/gin"
)

type MockPhotosHandler struct {
	DeletePhotoMock func(*gin.Context)
	UpdatePhotoMock func(*gin.Context)
}

func (m *MockPhotosHandler) DeletePhoto(c *gin.Context) {
	m.DeletePhotoMock(c)
}

func (m *MockPhotosHandler) UpdatePhoto(c *gin.Context) {
	m.UpdatePhotoMock(c)
}
