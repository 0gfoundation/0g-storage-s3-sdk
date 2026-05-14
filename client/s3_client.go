package client

import (
	"context"
	"errors"
	"fmt"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3ClientParams configures NewS3Client.
type S3ClientParams struct {
	// EndpointURL is the gateway's S3 endpoint, typically from
	// SignupResult.EndpointURL.
	EndpointURL string

	// Credentials are the AKID + secret from a successful Signup.
	Credentials Credentials

	// Region is the AWS region string. The gateway doesn't enforce
	// this — any non-empty value works — but the AWS SDK rejects
	// requests when it's missing. Default: "us-east-1".
	Region string
}

// NewS3Client returns an *s3.Client configured to talk to the
// gateway: custom endpoint, path-style addressing (the gateway
// doesn't do virtual-host bucket subdomains), SigV4 signing wired
// with the supplied credentials. The returned client is the
// standard `github.com/aws/aws-sdk-go-v2/service/s3` type — use it
// exactly as you would against AWS S3.
//
// For a one-time programmatic setup you can chain Signup → NewS3Client:
//
//	signup, err := client.Signup(ctx, signupParams)
//	if err != nil { ... }
//	s3c, err := client.NewS3Client(ctx, client.S3ClientParams{
//	    EndpointURL: signup.EndpointURL,
//	    Credentials: signup.Credentials,
//	})
//	_, err = s3c.PutObject(ctx, &s3.PutObjectInput{...})
func NewS3Client(ctx context.Context, p S3ClientParams) (*s3.Client, error) {
	if p.EndpointURL == "" {
		return nil, errors.New("s3 client: EndpointURL required")
	}
	if p.Credentials.AccessKeyID == "" || p.Credentials.SecretAccessKey == "" {
		return nil, errors.New("s3 client: Credentials (AccessKeyID + SecretAccessKey) required")
	}
	region := p.Region
	if region == "" {
		region = "us-east-1"
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			p.Credentials.AccessKeyID,
			p.Credentials.SecretAccessKey,
			"",
		)),
	)
	if err != nil {
		return nil, fmt.Errorf("aws config: %w", err)
	}

	return s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = &p.EndpointURL
		// Gateway routes /{bucket}/{key} (path-style), not
		// <bucket>.host/key (virtual-host); virtual-host requires
		// per-bucket DNS the gateway doesn't provision.
		o.UsePathStyle = true
	}), nil
}
