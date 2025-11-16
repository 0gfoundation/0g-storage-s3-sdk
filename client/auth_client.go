package client

import (
	"fmt"
)

// AuthClient handles authentication operations
type AuthClient struct {
	BaseURL    string
	httpClient *HTTPClient
}

// NewAuthClient creates a new authentication client
func NewAuthClient(baseURL string) *AuthClient {
	return &AuthClient{
		BaseURL:    baseURL,
		httpClient: NewHTTPClient(baseURL),
	}
}

// GetNonce retrieves a nonce for signing
// This corresponds to POST /api/auth/getNonce
func (c *AuthClient) GetNonce() (*GetNonceResponse, error) {
	var result GetNonceResponse

	// The server expects a POST request, but doesn't require a body
	err := c.httpClient.Post("/api/auth/getNonce", map[string]interface{}{}, &result)
	if err != nil {
		return nil, fmt.Errorf("failed to get nonce: %w", err)
	}

	return &result, nil
}

// VerifySignature verifies a signature and returns authentication credentials
// This corresponds to POST /api/auth/verifySignature
func (c *AuthClient) VerifySignature(message, signature string) (*VerifySignResult, error) {
	request := AuthRequest{
		Message:   message,
		Signature: signature,
	}

	var result VerifySignResult
	err := c.httpClient.Post("/api/auth/verifySignature", request, &result)
	if err != nil {
		return nil, fmt.Errorf("failed to verify signature: %w", err)
	}

	return &result, nil
}

// SetAuthToken sets the authentication token for subsequent requests
func (c *AuthClient) SetAuthToken(token string) {
	c.httpClient.SetAuthToken(token)
}

// SetSessionToken sets the session token header for authenticated requests
func (c *AuthClient) SetSessionToken(sessionToken string) {
	c.httpClient.SetHeader("X-Session-Token", sessionToken)
}
