// Package client is the Go SDK for the 0G Storage S3 gateway.
//
// The gateway speaks S3 — for PUT/GET/HEAD/LIST/DELETE/multipart use
// the standard `github.com/aws/aws-sdk-go-v2/service/s3` package
// directly with the credentials returned by Signup. This SDK only
// covers the 0G-specific bits that S3 SDKs can't do on their own:
//
//   - Signup    — POST /api/auth/signup with an EIP-712 RegisterStream
//                 signature; handles 425 Too Early retries
//   - Deposit   — S3StorageServing.depositForUser(user) to fund a
//                 user's buffer balance
//   - NewS3Client — convenience factory that returns a properly
//                 configured *s3.Client (path-style, SigV4, custom
//                 endpoint) wired with the credentials from Signup
package client
