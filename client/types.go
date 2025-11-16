package client

import (
	"github.com/spruceid/siwe-go"
)

// Credentials represents AWS-style credentials
type Credentials struct {
	AccessKeyID     string `json:"accessKeyId"`
	SecretAccessKey string `json:"secretAccessKey"`
	SessionToken    string `json:"sessionToken"`
}

// VerifySignResult represents the result from signature verification
type VerifySignResult struct {
	Credentials
	Expiration   int64  `json:"expiration"`
	AccessBucket string `json:"accessBucket"`
	FolderPath   string `json:"folderPath"`
	Token        string `json:"token"`
}

// GetNonceResponse represents response for getNonce endpoint
type GetNonceResponse struct {
	Nonce string `json:"nonce"`
}

// AuthRequest represents the auth request with message text and signature
type AuthRequest struct {
	Message   string `json:"message"`
	Signature string `json:"signature"`
}

// SIWEMessage is an alias for the standard SIWE message type
type SIWEMessage = siwe.Message
