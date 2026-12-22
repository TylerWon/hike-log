package handler_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/TylerWon/hike-log/backend/src/auth"
	"github.com/TylerWon/hike-log/backend/src/config"
	"github.com/TylerWon/hike-log/backend/src/handler"
	"github.com/TylerWon/hike-log/backend/src/metrics"
	"github.com/TylerWon/hike-log/backend/src/middleware"
	"github.com/TylerWon/hike-log/backend/src/models"
	"github.com/TylerWon/hike-log/backend/src/photostorage"
	"github.com/TylerWon/hike-log/backend/src/s3client"
	"github.com/TylerWon/hike-log/backend/src/store"
	"github.com/TylerWon/hike-log/backend/src/testutils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
)

type photosHandlerTestSuite struct {
	suite.Suite
	auth         auth.Auth
	middleware   *middleware.Middleware
	photoStorage photostorage.PhotoStorage
	s3Client     s3client.S3Client
	store        store.Store
	suiteDB      *testutils.TestSuiteDB
	router       *gin.Engine
}

func (suite *photosHandlerTestSuite) SetupSuite() {
	suite.suiteDB = testutils.NewTestSuiteDB(suite.T())
	suite.store = testutils.NewStore(suite.T(), suite.suiteDB.TestDB)
	suite.s3Client = testutils.NewS3Client(suite.T(), "", config.AWSConfig{})
	suite.photoStorage = testutils.NewPhotoStorage(suite.T(), suite.s3Client, "")
	suite.auth = testutils.NewAuth(suite.T(), config.AuthConfig{})
	suite.middleware = testutils.NewMiddleware(suite.T(), suite.auth, metrics.New(), "")
	suite.router = testutils.NewPhotosRouter(
		suite.T(),
		testutils.NewPhotosHandler(suite.T(), suite.store, suite.photoStorage),
		suite.middleware,
	)
}

func (suite *photosHandlerTestSuite) TearDownSuite() {
	suite.suiteDB.Teardown(suite.T())
}

func (suite *photosHandlerTestSuite) SetupTest() {
	suite.suiteDB.Reset(suite.T())
}

func TestPhotosTestSuite(t *testing.T) {
	suite.Run(t, new(photosHandlerTestSuite))
}

func (suite *photosHandlerTestSuite) TestNewPhotosHandler_CreatesPhotosHandler() {
	h := handler.NewPhotosHandler(suite.store, suite.photoStorage)
	suite.Require().NotNil(h)
}

func (suite *photosHandlerTestSuite) TestDeletePhoto_Returns401ErrorWhenUnauthorized() {
	photo := testutils.ConstructAndSaveHikes(suite.T(), 1, suite.store, suite.photoStorage, true)[0].Photos[0]
	objectKey := suite.photoStorage.GetPhotoObjectKey(photo.SrcUrl)
	_, err := suite.s3Client.PutObject(
		context.TODO(),
		objectKey,
		strings.NewReader("content"),
		"image/png",
	)
	suite.Require().NoError(err)

	res := testutils.SendRequest(suite.T(), suite.router, http.MethodDelete, fmt.Sprintf("/photos/%d", photo.ID), nil) // Missing session cookie
	suite.Require().Equal(http.StatusUnauthorized, res.Code)

	suite.s3Client.DeleteObject(context.TODO(), objectKey)
}

func (suite *photosHandlerTestSuite) TestDeletePhoto_Returns400ErrorWhenPhotoIDIsInvalid() {
	res := testutils.SendRequest(suite.T(),
		suite.router,
		http.MethodDelete,
		"/photos/abc",
		nil,
		testutils.CreateSessionCookie(suite.T(), suite.auth),
	)
	suite.Require().Equal(http.StatusBadRequest, res.Code)
}

func (suite *photosHandlerTestSuite) TestDeletePhoto_Returns404ErrorWhenPhotoDoesNotExist() {
	res := testutils.SendRequest(suite.T(),
		suite.router,
		http.MethodDelete,
		"/photos/1",
		nil,
		testutils.CreateSessionCookie(suite.T(), suite.auth),
	)
	suite.Require().Equal(http.StatusNotFound, res.Code)
}

func (suite *photosHandlerTestSuite) TestDeletePhoto_Returns500ErrorWhenDBErrors() {
	mockStore := store.MockStore{GetPhotoByIDError: errors.New("Something went wrong")}
	photosHandler := testutils.NewPhotosHandler(suite.T(), &mockStore, suite.photoStorage)
	router := testutils.NewPhotosRouter(suite.T(), photosHandler, suite.middleware)

	photo := testutils.ConstructAndSaveHikes(suite.T(), 1, suite.store, suite.photoStorage, true)[0].Photos[0]

	res := testutils.SendRequest(suite.T(),
		router,
		http.MethodDelete,
		fmt.Sprintf("/photos/%d", photo.ID),
		nil,
		testutils.CreateSessionCookie(suite.T(), suite.auth),
	)
	suite.Require().Equal(http.StatusInternalServerError, res.Code)
}

func (suite *photosHandlerTestSuite) TestDeletePhoto_DeletesPhotoButS3ObjectDeleteErrors() {
	mockPhotoStorage := photostorage.MockPhotoStorage{
		DeletePhotoError: errors.New("Something went wrong"),
	}
	photosHandler := testutils.NewPhotosHandler(suite.T(), suite.store, &mockPhotoStorage)
	router := testutils.NewPhotosRouter(suite.T(), photosHandler, suite.middleware)

	photo := testutils.ConstructAndSaveHikes(suite.T(), 1, suite.store, suite.photoStorage, true)[0].Photos[0]
	objectKey := suite.photoStorage.GetPhotoObjectKey(photo.SrcUrl)
	_, err := suite.s3Client.PutObject(
		context.TODO(),
		objectKey,
		strings.NewReader("content"),
		"image/png",
	)
	suite.Require().NoError(err)

	res := testutils.SendRequest(suite.T(),
		router,
		http.MethodDelete,
		fmt.Sprintf("/photos/%d", photo.ID),
		nil,
		testutils.CreateSessionCookie(suite.T(), suite.auth),
	)
	suite.Require().Equal(http.StatusOK, res.Code)

	_, err = suite.store.GetPhotoByID(photo.ID)
	suite.Require().Error(err)

	exists, err := suite.s3Client.DoesObjectExist(context.TODO(), objectKey)
	suite.Require().NoError(err)
	suite.Require().True(exists)

	suite.s3Client.DeleteObject(context.TODO(), objectKey)
}

func (suite *photosHandlerTestSuite) TestDeletePhoto_DeletesPhotoAndS3Object() {
	photo := testutils.ConstructAndSaveHikes(suite.T(), 1, suite.store, suite.photoStorage, true)[0].Photos[0]
	objectKey := suite.photoStorage.GetPhotoObjectKey(photo.SrcUrl)
	_, err := suite.s3Client.PutObject(
		context.TODO(),
		objectKey,
		strings.NewReader("content"),
		"image/png",
	)
	suite.Require().NoError(err)

	res := testutils.SendRequest(suite.T(),
		suite.router,
		http.MethodDelete,
		fmt.Sprintf("/photos/%d", photo.ID),
		nil,
		testutils.CreateSessionCookie(suite.T(), suite.auth),
	)
	suite.Require().Equal(http.StatusOK, res.Code)

	_, err = suite.store.GetPhotoByID(photo.ID)
	suite.Require().Error(err)

	exists, err := suite.s3Client.DoesObjectExist(context.TODO(), objectKey)
	suite.Require().NoError(err)
	suite.Require().False(exists)
}

func (suite *photosHandlerTestSuite) TestUpdatePhoto_Returns401ErrorWhenUnauthorized() {
	photo := testutils.ConstructAndSaveHikes(suite.T(), 1, suite.store, suite.photoStorage, true)[0].Photos[0]

	body := map[string]any{
		"caption":      "Updated caption",
		"displayOrder": 2,
	}
	reqBody := testutils.SerializeJSONRequestBody(suite.T(), body)
	res := testutils.SendRequest(suite.T(), suite.router, http.MethodPut, fmt.Sprintf("/photos/%d", photo.ID), reqBody) // Missing session cookie

	suite.Require().Equal(http.StatusUnauthorized, res.Code)
}

func (suite *photosHandlerTestSuite) TestUpdatePhoto_Returns400ErrorWhenPhotoIDIsInvalid() {
	res := testutils.SendRequest(suite.T(),
		suite.router,
		http.MethodPut,
		"/photos/abc",
		nil,
		testutils.CreateSessionCookie(suite.T(), suite.auth),
	)
	suite.Require().Equal(http.StatusBadRequest, res.Code)
}

func (suite *photosHandlerTestSuite) TestUpdatePhoto_Returns404ErrorWhenPhotoDoesNotExist() {
	body := map[string]any{
		"caption":      "Updated caption",
		"displayOrder": 2,
	}
	reqBody := testutils.SerializeJSONRequestBody(suite.T(), body)
	res := testutils.SendRequest(suite.T(),
		suite.router,
		http.MethodPut,
		"/photos/1",
		reqBody,
		testutils.CreateSessionCookie(suite.T(), suite.auth),
	)
	suite.Require().Equal(http.StatusNotFound, res.Code)
}

func (suite *photosHandlerTestSuite) TestUpdatePhoto_Returns400ErrorWhenRequestBodyHasInvalidFields() {
	photo := testutils.ConstructAndSaveHikes(suite.T(), 1, suite.store, suite.photoStorage, true)[0].Photos[0]

	body := map[string]any{
		"caption":      "Updated caption",
		"displayOrder": 0, // must be > 0
	}
	reqBody := testutils.SerializeJSONRequestBody(suite.T(), body)
	res := testutils.SendRequest(suite.T(),
		suite.router,
		http.MethodPut,
		fmt.Sprintf("/photos/%d", photo.ID),
		reqBody,
		testutils.CreateSessionCookie(suite.T(), suite.auth),
	)

	suite.Require().Equal(http.StatusBadRequest, res.Code)
}

func (suite *photosHandlerTestSuite) TestUpdatePhoto_Returns400ErrorWhenRequestBodyIsMissingFields() {
	photo := testutils.ConstructAndSaveHikes(suite.T(), 1, suite.store, suite.photoStorage, true)[0].Photos[0]

	body := map[string]any{
		"caption": "Updated caption",
	}
	reqBody := testutils.SerializeJSONRequestBody(suite.T(), body)
	res := testutils.SendRequest(suite.T(),
		suite.router,
		http.MethodPut,
		fmt.Sprintf("/photos/%d", photo.ID),
		reqBody,
		testutils.CreateSessionCookie(suite.T(), suite.auth),
	)

	suite.Require().Equal(http.StatusBadRequest, res.Code)
}

func (suite *photosHandlerTestSuite) TestUpdatePhoto_Returns500ErrorWhenDBErrors() {
	photo := testutils.ConstructAndSaveHikes(suite.T(), 1, suite.store, suite.photoStorage, true)[0].Photos[0]

	mockStore := store.MockStore{
		GetPhotoByIDResult: &photo,
		UpdateRecordError:  errors.New("Something went wrong"),
	}
	photosHandler := testutils.NewPhotosHandler(suite.T(), &mockStore, suite.photoStorage)
	router := testutils.NewPhotosRouter(suite.T(), photosHandler, suite.middleware)

	body := map[string]any{
		"caption":      "Updated caption",
		"displayOrder": 2,
	}
	reqBody := testutils.SerializeJSONRequestBody(suite.T(), body)
	res := testutils.SendRequest(suite.T(),
		router,
		http.MethodPut,
		fmt.Sprintf("/photos/%d", photo.ID),
		reqBody,
		testutils.CreateSessionCookie(suite.T(), suite.auth),
	)

	suite.Require().Equal(http.StatusInternalServerError, res.Code)
}

func (suite *photosHandlerTestSuite) TestUpdatePhoto_UpdatesPhoto() {
	photo := testutils.ConstructAndSaveHikes(suite.T(), 1, suite.store, suite.photoStorage, true)[0].Photos[0]

	body := map[string]any{
		"caption":      "Updated caption",
		"displayOrder": 2,
	}
	reqBody := testutils.SerializeJSONRequestBody(suite.T(), body)
	res := testutils.SendRequest(suite.T(),
		suite.router,
		http.MethodPut,
		fmt.Sprintf("/photos/%d", photo.ID),
		reqBody,
		testutils.CreateSessionCookie(suite.T(), suite.auth),
	)

	suite.Require().Equal(http.StatusOK, res.Code)

	updated, err := suite.store.GetPhotoByID(photo.ID)
	suite.Require().NoError(err)

	expected := models.Photo{
		ID:           photo.ID,
		SrcUrl:       photo.SrcUrl,
		Caption:      "Updated caption",
		DisplayOrder: 2,
		HikeID:       photo.HikeID,
	}
	suite.Require().Equal(expected, *updated)
}

func (suite *photosHandlerTestSuite) TestUpdatePhoto_UpdatesPhotoWhenOptionalFieldMissing() {
	photo := testutils.ConstructAndSaveHikes(suite.T(), 1, suite.store, suite.photoStorage, true)[0].Photos[0]

	body := map[string]any{
		"displayOrder": 2,
	}
	reqBody := testutils.SerializeJSONRequestBody(suite.T(), body)
	res := testutils.SendRequest(suite.T(),
		suite.router,
		http.MethodPut,
		fmt.Sprintf("/photos/%d", photo.ID),
		reqBody,
		testutils.CreateSessionCookie(suite.T(), suite.auth),
	)

	suite.Require().Equal(http.StatusOK, res.Code)

	updated, err := suite.store.GetPhotoByID(photo.ID)
	suite.Require().NoError(err)

	expected := models.Photo{
		ID:           photo.ID,
		SrcUrl:       photo.SrcUrl,
		Caption:      photo.Caption,
		DisplayOrder: 2,
		HikeID:       photo.HikeID,
	}
	suite.Require().Equal(expected, *updated)
}
