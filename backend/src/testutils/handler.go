package testutils

import (
	"testing"

	"github.com/TylerWon/hike-log/backend/src/auth"
	"github.com/TylerWon/hike-log/backend/src/database"
	"github.com/TylerWon/hike-log/backend/src/handler"
	handlerMocks "github.com/TylerWon/hike-log/backend/src/handler/mocks"
	"github.com/TylerWon/hike-log/backend/src/photostorage"
	"github.com/TylerWon/hike-log/backend/src/store"
)

func registerValidators(t *testing.T) {
	t.Helper()

	validatorManager, err := handler.NewValidatorManager()
	if err != nil {
		t.Fatal("Failed to create validator manager: ", err)
	}

	err = validatorManager.RegisterValidators()
	if err != nil {
		t.Fatal("Failed to register custom validators: ", err)
	}
}

// Creates a Handler to use during testing. Allows injection of internal dependencies to allow for mocking.
func NewHandler(
	t *testing.T,
	authHandler handler.AuthHandler,
	healthHandler handler.HealthHandler,
	hikesHandler handler.HikesHandler,
	photosHandler handler.PhotosHandler,
) *handler.Handler {
	t.Helper()

	registerValidators(t)

	if authHandler == nil {
		authHandler = &handlerMocks.MockAuthHandler{}
	}
	if healthHandler == nil {
		healthHandler = &handlerMocks.MockHealthHandler{}
	}
	if hikesHandler == nil {
		hikesHandler = &handlerMocks.MockHikesHandler{}
	}
	if photosHandler == nil {
		photosHandler = &handlerMocks.MockPhotosHandler{}
	}

	return &handler.Handler{
		Auth:   authHandler,
		Health: healthHandler,
		Hikes:  hikesHandler,
		Photos: photosHandler,
	}
}

// Creates an AuthHandler to use during testing.
func NewAuthHandler(t *testing.T, auth auth.Auth) handler.AuthHandler {
	t.Helper()
	registerValidators(t)
	return handler.NewAuthHandler(auth)
}

// Creates a HikesHandler to use during testing.
func NewHikesHandler(t *testing.T, store store.Store, photoStorage photostorage.PhotoStorage) handler.HikesHandler {
	t.Helper()
	registerValidators(t)
	return handler.NewHikesHandler(store, photoStorage)
}

// Creates a PhotosHandler to use during testing.
func NewPhotosHandler(t *testing.T, store store.Store, photoStorage photostorage.PhotoStorage) handler.PhotosHandler {
	t.Helper()
	registerValidators(t)
	return handler.NewPhotosHandler(store, photoStorage)
}

// Creates a HealthHandler to use during testing.
func NewHealthHandler(t *testing.T, db database.Database) handler.HealthHandler {
	t.Helper()
	return handler.NewHealthHandler(db)
}
