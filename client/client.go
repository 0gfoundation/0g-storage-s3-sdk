package client

// Client is the main SDK client that provides access to all services
type Client struct {
	BaseURL   string
	Auth      *AuthClient
	SIWEUtils *SIWEUtils
}

// New creates a new SDK client instance
func New(baseURL string) *Client {
	return &Client{
		BaseURL:   baseURL,
		Auth:      NewAuthClient(baseURL),
		SIWEUtils: NewSIWEUtils(),
	}
}

// Upload creates a new Upload instance for uploading objects to 0g-storage
// This provides a convenient way to create uploads directly from the client
func (c *Client) Upload(params UploadParams, options *UploadOptions) *Upload {
	return NewUpload(c.BaseURL, params, options)
}

// NewBucket creates a new BucketClient instance (TypeScript SDK style)
// This provides the same API as the TypeScript SDK for bucket operations
func (c *Client) NewBucket(config BucketClientConfig) *BucketClient {
	// If endpoint is not provided, use the client's base URL
	if config.Endpoint == "" {
		config.Endpoint = c.BaseURL
	}
	return NewBucketClient(config)
}
