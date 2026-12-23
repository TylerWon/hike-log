package mocks

import (
	"context"

	s3Sdk "github.com/aws/aws-sdk-go-v2/service/s3"
)

type MockClient struct {
	DeleteObjectResult  *s3Sdk.DeleteObjectOutput
	DeleteObjectError   error
	DeleteObjectsResult *s3Sdk.DeleteObjectsOutput
	DeleteObjectsError  error
	HeadObjectResult    *s3Sdk.HeadObjectOutput
	HeadObjectError     error
	ListObjectsResult   *s3Sdk.ListObjectsV2Output
	ListObjectsError    error
	PutObjectResult     *s3Sdk.PutObjectOutput
	PutObjectError      error
}

func (m *MockClient) DeleteObject(
	ctx context.Context,
	params *s3Sdk.DeleteObjectInput,
	optFns ...func(*s3Sdk.Options),
) (*s3Sdk.DeleteObjectOutput, error) {
	return m.DeleteObjectResult, m.DeleteObjectError
}

func (m *MockClient) DeleteObjects(
	ctx context.Context,
	params *s3Sdk.DeleteObjectsInput,
	optFns ...func(*s3Sdk.Options),
) (*s3Sdk.DeleteObjectsOutput, error) {
	return m.DeleteObjectsResult, m.DeleteObjectsError
}

func (m *MockClient) HeadObject(
	ctx context.Context,
	params *s3Sdk.HeadObjectInput,
	optFns ...func(*s3Sdk.Options),
) (*s3Sdk.HeadObjectOutput, error) {
	return m.HeadObjectResult, m.HeadObjectError
}

func (m *MockClient) ListObjectsV2(
	ctx context.Context,
	params *s3Sdk.ListObjectsV2Input,
	optFns ...func(*s3Sdk.Options),
) (*s3Sdk.ListObjectsV2Output, error) {
	return m.ListObjectsResult, m.ListObjectsError
}

func (m *MockClient) PutObject(
	ctx context.Context,
	params *s3Sdk.PutObjectInput,
	optFns ...func(*s3Sdk.Options),
) (*s3Sdk.PutObjectOutput, error) {
	return m.PutObjectResult, m.PutObjectError
}
