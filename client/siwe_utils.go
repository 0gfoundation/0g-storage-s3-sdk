package client

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/spruceid/siwe-go"
)

// Constants that match the server-side defaults
const (
	DefaultDomain    = "0g-storage-s3-server"
	DefaultStatement = "Sign in to 0G Storage S3 Server"
	DefaultVersion   = "1"
	DefaultChainID   = 16602
)

// SIWEUtils provides utility functions for working with Sign-In with Ethereum messages
type SIWEUtils struct{}

// NewSIWEUtils creates a new instance of SIWE utilities
func NewSIWEUtils() *SIWEUtils {
	return &SIWEUtils{}
}

// GenerateNonce generates a cryptographically secure nonce for SIWE messages
func (s *SIWEUtils) GenerateNonce() (string, error) {
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// ParseMessage parses a SIWE message string using the standard library
func (s *SIWEUtils) ParseMessage(messageText string) (*SIWEMessage, error) {
	return siwe.ParseMessage(messageText)
}

// FormatSIWEMessage formats a SIWEMessage struct into the standard EIP-4361 string format
func (s *SIWEUtils) FormatSIWEMessage(msg *SIWEMessage) string {
	return msg.String()
}

// CreateSIWEMessage creates a standard SIWE message with server-side defaults
func (s *SIWEUtils) CreateSIWEMessage(domain, address, uri, nonce string, chainID int) (*SIWEMessage, error) {
	now := time.Now()
	expirationTime := now.Add(24 * time.Hour) // Expires in 24 hours

	// Use exact SIWE field names from EIP-4361 in camelCase
	options := map[string]any{
		"statement":      DefaultStatement,
		"version":        DefaultVersion,
		"chainId":        chainID,
		"issuedAt":       now,
		"expirationTime": expirationTime,
	}

	msg, err := siwe.InitMessage(domain, address, uri, nonce, options)
	if err != nil {
		return nil, err
	}

	return msg, nil
}

// CreateSIWEMessageWithDefaults creates a SIWE message using server defaults for domain and chainID
func (s *SIWEUtils) CreateSIWEMessageWithDefaults(address, uri, nonce string) (*SIWEMessage, error) {
	return s.CreateSIWEMessage(DefaultDomain, address, uri, nonce, DefaultChainID)
}

// CreateAndFormatSIWEMessage creates and formats a SIWE message in one step
func (s *SIWEUtils) CreateAndFormatSIWEMessage(domain, address, uri, nonce string, chainID int) (string, error) {
	msg, err := s.CreateSIWEMessage(domain, address, uri, nonce, chainID)
	if err != nil {
		return "", err
	}
	return s.FormatSIWEMessage(msg), nil
}

// VerifyMessage verifies a SIWE message and signature using the standard library
func (s *SIWEUtils) VerifyMessage(messageText, signature string) (*SIWEMessage, error) {
	// Parse the message
	msg, err := s.ParseMessage(messageText)
	if err != nil {
		return nil, err
	}

	// Convert signature to proper format (removing 0x prefix if present)
	if len(signature) > 2 && signature[:2] == "0x" {
		signature = signature[2:]
	}

	// Verify the message
	_, err = msg.Verify(signature, nil, nil, nil)
	if err != nil {
		return nil, err
	}

	return msg, nil
}
