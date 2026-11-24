#!/bin/bash

# Script which initializes AWS resources for LocalStack. It gets mounted at /etc/localstack/init/ready.d/ of the
# LocalStack container and automatically runs once the container is healthy.

set -euo pipefail

BUCKET_NAME="hike-log"

# Create S3 buckets (one for app, one for testing)
awslocal s3 mb "s3://${BUCKET_NAME}"
awslocal s3 mb "s3://${BUCKET_NAME}-test-bucket"

# Apply CORS to the S3 bucket to allow frontend to use presigned PUT URLs
FRONTEND_URL="http://localhost:5173"
CORS_CONFIG="$(cat <<EOF
{
  "CORSRules": [
    {
      "AllowedOrigins": ["${FRONTEND_URL}"],
      "AllowedMethods": ["PUT"],
      "AllowedHeaders": ["Content-Type", "Content-Length"]
    }
  ]
}
EOF
)"
awslocal s3api put-bucket-cors --bucket "${BUCKET_NAME}" --cors-configuration "${CORS_CONFIG}"

# Allow public reads on S3 bucket. Prod uses CloudFront + OAC instead. LocalStack free subscription does not include 
# CloudFront so have to make S3 bucket public.
BUCKET_POLICY="$(cat <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "PublicReadGetObject",
      "Effect": "Allow",
      "Principal": "*",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::${BUCKET_NAME}/*"
    }
  ]
}
EOF
)"
awslocal s3api put-bucket-policy --bucket "${BUCKET_NAME}" --policy "${BUCKET_POLICY}"
