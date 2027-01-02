package router

import (
	"errors"
	"net/http"
	"time"

	"github.com/TylerWon/hike-log/backend/src/handler"
	"github.com/TylerWon/hike-log/backend/src/middleware"
	"github.com/gin-gonic/gin"
)

const apiBasePath = "/api/v1"

// Creates a Gin router and registers middleware and API routes.
func New(h *handler.Handler, m *middleware.Middleware) (*gin.Engine, error) {
	if h == nil {
		return nil, errors.New("handler is nil")
	} else if m == nil {
		return nil, errors.New("middleware is nil")
	}

	router := gin.New()
	router.Use(m.AssignRequestID, m.LogRequest, m.RecordResponseStatus, m.Recovery, m.CORS)

	apiRouteGroup := router.Group(apiBasePath)
	RegisterAuthRoutes(apiRouteGroup, h.Auth, m)
	RegisterHikesRoutes(apiRouteGroup, h.Hikes, m)
	RegisterPhotosRoutes(apiRouteGroup, h.Photos, m)

	RegisterHealthRoutes(router, h.Health)

	return router, nil
}

// Registers authentication API routes under the given routeGroup.
func RegisterAuthRoutes(routeGroup *gin.RouterGroup, h handler.AuthHandler, m *middleware.Middleware) {
	loginRateLimiter := middleware.NewRateLimiter(10, 15*time.Minute)

	auth := routeGroup.Group("/auth")
	{
		auth.POST("", m.RateLimit(loginRateLimiter), h.Login)
		auth.GET("", h.CheckAuth)
	}
}

// Registers hike API routes under the given routeGroup.
func RegisterHikesRoutes(routeGroup *gin.RouterGroup, h handler.HikesHandler, m *middleware.Middleware) {
	hikes := routeGroup.Group("/hikes")
	{
		hikes.GET("", h.ListHikes)
		hikes.POST("", m.RequireAuth, h.CreateHike)

		hike := hikes.Group("/:hikeId")
		{
			hike.DELETE("", m.RequireAuth, h.DeleteHike)
			hike.PUT("", m.RequireAuth, h.UpdateHike)

			photos := hike.Group("/photos")
			{
				photos.POST("", m.RequireAuth, h.CreatePhotos)
				photos.POST("/presigned-urls", m.RequireAuth, h.CreatePresignedURLs)
			}
		}
	}
}

// Registers photo API routes under the given routeGroup.
func RegisterPhotosRoutes(routeGroup *gin.RouterGroup, h handler.PhotosHandler, m *middleware.Middleware) {
	photos := routeGroup.Group("/photos")
	{
		photo := photos.Group("/:photoId")
		{
			photo.DELETE("", m.RequireAuth, h.DeletePhoto)
			photo.PUT("", m.RequireAuth, h.UpdatePhoto)
		}
	}
}

// Registers the health probe routes on the given router.
func RegisterHealthRoutes(router *gin.Engine, h handler.HealthHandler) {
	// Register /health for both HEAD and GET as both method types are commonly used for health checks
	router.Match([]string{http.MethodGet, http.MethodHead}, "/health", h.HealthCheck)
}
