package testutils

import (
	"net/http"
	"testing"

	"github.com/TylerWon/hike-log/backend/src/handler"
	"github.com/TylerWon/hike-log/backend/src/middleware"
	"github.com/TylerWon/hike-log/backend/src/router"
	"github.com/gin-gonic/gin"
)

// Creates a router with only auth routes.
func NewAuthRouter(t *testing.T, h *handler.AuthHandler, m *middleware.Middleware) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	router.RegisterAuthRoutes(r.Group(""), h, m)
	return r
}

// Creates a router with only hike routes.
func NewHikesRouter(t *testing.T, h *handler.HikesHandler, m *middleware.Middleware) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	router.RegisterHikesRoutes(r.Group(""), h, m)
	return r
}

// Creates a router with only photo routes.
func NewPhotosRouter(t *testing.T, h *handler.PhotosHandler, m *middleware.Middleware) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	router.RegisterPhotosRoutes(r.Group(""), h, m)
	return r
}

// Creates a router with health and ready routes.
func NewHealthRouter(t *testing.T, h *handler.HealthHandler) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	router.RegisterHealthRoutes(r, h)
	return r
}

/*
Creates a new router with some routes that return various responses for testing. Optionally middleware can be
provided to be registered on the router.
*/
func NewTestRouter(t *testing.T, middlewares ...gin.HandlerFunc) *gin.Engine {
	t.Helper()

	router := gin.New()
	router.Use(middlewares...)

	router.GET("/ok", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/bad", func(c *gin.Context) { c.Status(http.StatusBadRequest) })
	router.GET("/fail", func(c *gin.Context) { c.Status(http.StatusInternalServerError) })
	router.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/ready", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/panic", func(c *gin.Context) { panic("boom") })

	return router
}
