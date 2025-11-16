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
