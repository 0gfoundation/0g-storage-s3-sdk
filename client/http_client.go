package client

import (
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

// HTTPClient wraps the resty client for making HTTP requests
type HTTPClient struct {
	client  *resty.Client
	baseURL string
}

// NewHTTPClient creates a new HTTP client instance
func NewHTTPClient(baseURL string) *HTTPClient {
	client := resty.New()
	client.SetTimeout(30 * time.Second)
	client.SetRetryCount(3)
	client.SetRetryWaitTime(1 * time.Second)
	client.SetRetryMaxWaitTime(5 * time.Second)

	return &HTTPClient{
		client:  client,
		baseURL: baseURL,
	}
}

// Get performs a GET request
func (c *HTTPClient) Get(endpoint string, result interface{}) error {
	resp, err := c.client.R().
		SetResult(result).
		Get(c.baseURL + endpoint)

	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode() >= 400 {
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode(), resp.String())
	}

	return nil
}

// Post performs a POST request
func (c *HTTPClient) Post(endpoint string, body interface{}, result interface{}) error {
	resp, err := c.client.R().
		SetBody(body).
		SetResult(result).
		SetHeader("Content-Type", "application/json").
		Post(c.baseURL + endpoint)

	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode() >= 400 {
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode(), resp.String())
	}

	return nil
}

// Put performs a PUT request
func (c *HTTPClient) Put(endpoint string, body interface{}, result interface{}) error {
	resp, err := c.client.R().
		SetBody(body).
		SetResult(result).
		SetHeader("Content-Type", "application/json").
		Put(c.baseURL + endpoint)

	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode() >= 400 {
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode(), resp.String())
	}

	return nil
}

// Delete performs a DELETE request
func (c *HTTPClient) Delete(endpoint string, result interface{}) error {
	resp, err := c.client.R().
		SetResult(result).
		Delete(c.baseURL + endpoint)

	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode() >= 400 {
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode(), resp.String())
	}

	return nil
}

// SetAuthToken sets the authorization token for subsequent requests
func (c *HTTPClient) SetAuthToken(token string) {
	c.client.SetAuthToken(token)
}

// SetHeader sets a header for all subsequent requests
func (c *HTTPClient) SetHeader(key, value string) {
	c.client.SetHeader(key, value)
}
