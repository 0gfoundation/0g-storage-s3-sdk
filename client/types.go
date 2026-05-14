package client

import (
	"github.com/ethereum/go-ethereum/common"
)

// Credentials are the S3 access keys returned by Signup. Use them
// with NewS3Client (or any standard AWS S3 SDK) to access the
// gateway's S3 endpoints.
type Credentials struct {
	AccessKeyID     string
	SecretAccessKey string
}

// SignupResult is the full response from a successful Signup call.
type SignupResult struct {
	StreamID                common.Hash
	ServerID                uint
	EndpointURL             string         // S3 endpoint to point an S3 client at
	ServerDataWalletAddress common.Address // the gateway wallet the user GRANTed
	Credentials
}
