package mocks

import (
	"github.com/gin-gonic/gin"
)

type MockHikesHandler struct {
	CreateHikeMock          func(*gin.Context)
	CreatePhotosMock        func(*gin.Context)
	CreatePresignedURLsMock func(*gin.Context)
	DeleteHikeMock          func(*gin.Context)
	ListHikesMock           func(*gin.Context)
	UpdateHikeMock          func(*gin.Context)
}

func (m *MockHikesHandler) CreateHike(c *gin.Context) {
	m.CreateHikeMock(c)
}

func (m *MockHikesHandler) CreatePhotos(c *gin.Context) {
	m.CreatePhotosMock(c)
}

func (m *MockHikesHandler) CreatePresignedURLs(c *gin.Context) {
	m.CreatePresignedURLsMock(c)
}

func (m *MockHikesHandler) DeleteHike(c *gin.Context) {
	m.DeleteHikeMock(c)
}

func (m *MockHikesHandler) ListHikes(c *gin.Context) {
	m.ListHikesMock(c)
}

func (m *MockHikesHandler) UpdateHike(c *gin.Context) {
	m.UpdateHikeMock(c)
}
