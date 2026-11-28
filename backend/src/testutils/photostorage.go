package testutils

import (
	"testing"

	"github.com/TylerWon/hike-log/backend/src/photostorage"
	"github.com/TylerWon/hike-log/backend/src/s3client"
)

// Creates a PhotoStorage to use during testing. Arguments are optional and can be provided to override default values.
func NewPhotoStorage(
	t *testing.T,
	s3Client s3client.S3Client,
	bucketPublicURL string,
) photostorage.PhotoStorage {
	t.Helper()

	testConfig := NewTestConfig()

	if bucketPublicURL != "" {
		testConfig.AWS.S3.BucketPublicURL = bucketPublicURL
	}

	photoStorage, err := photostorage.New(s3Client, testConfig.AWS.S3.BucketPublicURL)
	if err != nil {
		t.Fatal("Failed to setup photo storage: ", err)
	}

	return photoStorage
}
