package mocks

import (
	"context"

	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	s3Sdk "github.com/aws/aws-sdk-go-v2/service/s3"
)

type MockPresignClient struct {
	PresignPutObjectResult *v4.PresignedHTTPRequest
	PresignPutObjectError  error
}

func (m *MockPresignClient) PresignPutObject(
	ctx context.Context,
	params *s3Sdk.PutObjectInput,
	optFns ...func(*s3Sdk.PresignOptions),
) (*v4.PresignedHTTPRequest, error) {
	return m.PresignPutObjectResult, m.PresignPutObjectError
}
