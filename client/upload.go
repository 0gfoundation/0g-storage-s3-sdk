package client

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"

	"github.com/go-resty/resty/v2"
)

// UploadConfig represents the 0g-storage specific upload configuration
type UploadConfig struct {
	// 0g-storage specific parameters
	Tags             string  `json:"tags"`             // X-0g-Tags (default: "0x")
	ExpectedReplica  uint    `json:"expectedReplica"`  // X-0g-Expected-Replica (default: 1)
	TaskSize         uint    `json:"taskSize"`         // X-0g-Task-Size (default: 10)
	FinalityRequired bool    `json:"finalityRequired"` // X-0g-Finality-Required (default: false)
	SkipTx           bool    `json:"skipTx"`           // X-0g-Skip-Tx (default: true)
	Fee              float64 `json:"fee"`              // X-0g-Fee (default: 0)
	Nonce            uint    `json:"nonce"`            // X-0g-Nonce (default: 0)
	MaxGasPrice      uint    `json:"maxGasPrice"`      // X-0g-Max-Gas-Price (default: 0)
	NRetries         int     `json:"nRetries"`         // X-0g-N-Retries (default: 0)
	Step             int64   `json:"step"`             // X-0g-Step (default: 15)
	Method           string  `json:"method"`           // X-0g-Method (default: "min")
	FullTrusted      bool    `json:"fullTrusted"`      // X-0g-Full-Trusted (default: true)
	FragmentSize     int64   `json:"fragmentSize"`     // X-0g-Fragment-Size (default: 4GB)
	Routines         int     `json:"routines"`         // X-0g-Routines (default: 8)
	Timeout          int     `json:"timeout"`          // X-0g-Timeout-Seconds (default: 0)
	Indexer          string  `json:"indexer"`          // X-0g-Indexer (default: "https://indexer-storage-turbo.0g.ai")
}

// UploadParams represents the parameters for upload
type UploadParams struct {
	Bucket string    `json:"bucket"` // S3 bucket name
	Key    string    `json:"key"`    // S3 object key
	Body   io.Reader `json:"-"`      // Data to upload
}

// UploadProgress represents upload progress information
type UploadProgress struct {
	Loaded int64 `json:"loaded"` // Bytes uploaded so far
	Total  int64 `json:"total"`  // Total bytes to upload
	Part   int   `json:"part"`   // Current part number (for multipart uploads)
}

// UploadResult represents the result of an upload operation
type UploadResult struct {
	Status     string   `json:"status"`     // "success" or "pending"
	TxHashes   []string `json:"txHashes"`   // transaction hashes from SubmitLogEntry (one per root)
	Key        string   `json:"key"`        // object key
	Bucket     string   `json:"bucket"`     // bucket name
	DataSize   int64    `json:"dataSize"`   // size of data uploaded
	UploadCost string   `json:"uploadCost"` // cost in wei as string
	Roots      []string `json:"roots"`      // merkle roots of uploaded fragments (one per txHash)
	ETag       string   `json:"etag"`       // ETag header value (comma-joined roots)
}

// Upload represents an upload operation with AWS SDK-style interface
type Upload struct {
	client       *HTTPClient
	params       UploadParams
	config       *UploadConfig
	credentials  *Credentials
	progressChan chan UploadProgress
	doneChan     chan UploadResult
	errorChan    chan error
	mu           sync.RWMutex
	ctx          context.Context
	cancel       context.CancelFunc
	contentType  string // MIME type for the upload
}

// UploadOptions represents options for creating an Upload
type UploadOptions struct {
	Credentials       *Credentials  // S3 credentials
	Config            *UploadConfig // 0g-storage specific configuration
	QueueSize         int           // Concurrency configuration (not used in simple implementation)
	PartSize          int64         // Size of each part for multipart uploads (not used in simple implementation)
	LeavePartsOnError bool          // Whether to leave parts on error (not used in simple implementation)
}

// NewUpload creates a new Upload instance (AWS SDK-style)
func NewUpload(baseURL string, params UploadParams, options *UploadOptions) *Upload {
	ctx, cancel := context.WithCancel(context.Background())

	config := getDefaultUploadConfig()
	if options != nil && options.Config != nil {
		config = options.Config
	}

	credentials := &Credentials{}
	if options != nil && options.Credentials != nil {
		credentials = options.Credentials
	}

	return &Upload{
		client:       NewHTTPClient(baseURL),
		params:       params,
		config:       config,
		credentials:  credentials,
		progressChan: make(chan UploadProgress, 10),
		doneChan:     make(chan UploadResult, 1),
		errorChan:    make(chan error, 1),
		ctx:          ctx,
		cancel:       cancel,
	}
}

// On adds event listeners for upload events (AWS SDK-style)
func (u *Upload) On(event string, handler func(interface{})) {
	go func() {
		for {
			select {
			case progress := <-u.progressChan:
				if event == "httpUploadProgress" {
					handler(progress)
				}
			case <-u.ctx.Done():
				return
			}
		}
	}()
}

// Done performs the upload and returns the result (AWS SDK-style)
func (u *Upload) Done() (*UploadResult, error) {
	go u.performUpload()

	select {
	case result := <-u.doneChan:
		return &result, nil
	case err := <-u.errorChan:
		return nil, err
	case <-u.ctx.Done():
		return nil, u.ctx.Err()
	}
}

// Abort cancels the upload operation
func (u *Upload) Abort() error {
	u.cancel()
	return nil
}

// performUpload executes the actual upload
func (u *Upload) performUpload() {
	defer close(u.progressChan)
	defer close(u.doneChan)
	defer close(u.errorChan)

	// Read the body to get size for progress tracking
	data, err := io.ReadAll(u.params.Body)
	if err != nil {
		u.errorChan <- fmt.Errorf("failed to read upload body: %w", err)
		return
	}

	totalSize := int64(len(data))

	// Send initial progress
	u.progressChan <- UploadProgress{
		Loaded: 0,
		Total:  totalSize,
		Part:   1,
	}

	// Create the upload request using the existing HTTPClient pattern
	endpoint := fmt.Sprintf("/%s/%s", u.params.Bucket, u.params.Key)

	// Create a resty request with custom headers
	req := u.client.client.R().
		SetBody(data).
		SetResult(&UploadResult{})

	// Set authentication headers if credentials are provided
	if u.credentials.SessionToken != "" {
		req.SetHeader("Authorization", fmt.Sprintf("Bearer %s", u.credentials.SessionToken))
	}

	// Set Content-Type if specified
	if u.contentType != "" {
		req.SetHeader("Content-Type", u.contentType)
	}

	// Set 0g-storage specific headers
	u.setUploadHeaders(req)

	// Send progress update
	u.progressChan <- UploadProgress{
		Loaded: totalSize,
		Total:  totalSize,
		Part:   1,
	}

	// Perform the upload using PUT
	resp, err := req.Put(u.client.baseURL + endpoint)
	if err != nil {
		u.errorChan <- fmt.Errorf("upload request failed: %w", err)
		return
	}

	if resp.StatusCode() >= 400 {
		u.errorChan <- fmt.Errorf("upload failed with status %d: %s", resp.StatusCode(), resp.String())
		return
	}

	// Parse result
	result := resp.Result().(*UploadResult)
	if result == nil {
		u.errorChan <- fmt.Errorf("failed to parse upload response")
		return
	}

	// Get ETag from response headers
	result.ETag = resp.Header().Get("ETag")

	u.doneChan <- *result
}

// setUploadHeaders sets the 0g-storage specific headers
func (u *Upload) setUploadHeaders(req *resty.Request) {
	if u.config.Tags != "" {
		req.SetHeader("X-0g-Tags", u.config.Tags)
	}
	if u.config.ExpectedReplica > 0 {
		req.SetHeader("X-0g-Expected-Replica", strconv.FormatUint(uint64(u.config.ExpectedReplica), 10))
	}
	if u.config.TaskSize > 0 {
		req.SetHeader("X-0g-Task-Size", strconv.FormatUint(uint64(u.config.TaskSize), 10))
	}
	req.SetHeader("X-0g-Finality-Required", strconv.FormatBool(u.config.FinalityRequired))
	req.SetHeader("X-0g-Skip-Tx", strconv.FormatBool(u.config.SkipTx))
	if u.config.Fee > 0 {
		req.SetHeader("X-0g-Fee", strconv.FormatFloat(u.config.Fee, 'f', -1, 64))
	}
	if u.config.Nonce > 0 {
		req.SetHeader("X-0g-Nonce", strconv.FormatUint(uint64(u.config.Nonce), 10))
	}
	if u.config.MaxGasPrice > 0 {
		req.SetHeader("X-0g-Max-Gas-Price", strconv.FormatUint(uint64(u.config.MaxGasPrice), 10))
	}
	if u.config.NRetries > 0 {
		req.SetHeader("X-0g-N-Retries", strconv.Itoa(u.config.NRetries))
	}
	if u.config.Step > 0 {
		req.SetHeader("X-0g-Step", strconv.FormatInt(u.config.Step, 10))
	}
	if u.config.Method != "" {
		req.SetHeader("X-0g-Method", u.config.Method)
	}
	req.SetHeader("X-0g-Full-Trusted", strconv.FormatBool(u.config.FullTrusted))
	if u.config.FragmentSize > 0 {
		req.SetHeader("X-0g-Fragment-Size", strconv.FormatInt(u.config.FragmentSize, 10))
	}
	if u.config.Routines > 0 {
		req.SetHeader("X-0g-Routines", strconv.Itoa(u.config.Routines))
	}
	if u.config.Timeout > 0 {
		req.SetHeader("X-0g-Timeout-Seconds", strconv.Itoa(u.config.Timeout))
	}
	if u.config.Indexer != "" {
		req.SetHeader("X-0g-Indexer", u.config.Indexer)
	}
}

// getDefaultUploadConfig returns default upload configuration matching server defaults
func getDefaultUploadConfig() *UploadConfig {
	return &UploadConfig{
		Tags:             "0x",
		ExpectedReplica:  1,
		TaskSize:         10,
		FinalityRequired: false,
		SkipTx:           true,
		Fee:              0.0,
		Nonce:            0,
		MaxGasPrice:      0,
		NRetries:         0,
		Step:             15,
		Method:           "min",
		FullTrusted:      true,
		FragmentSize:     4 * 1024 * 1024 * 1024, // 4GB
		Routines:         8,
		Timeout:          0,
		Indexer:          "https://indexer-storage-turbo.0g.ai",
	}
}

// BucketClient represents a client with credentials for bucket operations (TypeScript SDK style)
type BucketClient struct {
	credentials *Credentials
	endpoint    string
	bucket      string // extracted from endpoint or set explicitly
}

// BucketClientConfig represents the configuration for creating a BucketClient
type BucketClientConfig struct {
	AccessKeyID     string `json:"accessKeyId"`
	SecretAccessKey string `json:"secretAccessKey"`
	SessionToken    string `json:"sessionToken"`
	Endpoint        string `json:"endpoint"`
}

// BucketUploadParams represents upload parameters matching TypeScript SDK
type BucketUploadParams struct {
	Key         string    `json:"Key"`         // S3 object key (required)
	Body        io.Reader `json:"-"`           // Data to upload (required)
	ContentType string    `json:"ContentType"` // MIME type (optional)
}

// NewBucketClient creates a new BucketClient instance (TypeScript SDK style)
func NewBucketClient(config BucketClientConfig) *BucketClient {
	credentials := &Credentials{
		AccessKeyID:     config.AccessKeyID,
		SecretAccessKey: config.SecretAccessKey,
		SessionToken:    config.SessionToken,
	}

	// Extract bucket from endpoint if it follows pattern
	bucket := extractBucketFromEndpoint(config.Endpoint)

	return &BucketClient{
		credentials: credentials,
		endpoint:    config.Endpoint,
		bucket:      bucket,
	}
}

// Upload creates an upload operation (TypeScript SDK style)
func (bc *BucketClient) Upload(params BucketUploadParams) *Upload {
	// Create upload params
	uploadParams := UploadParams{
		Bucket: bc.bucket,
		Key:    params.Key,
		Body:   params.Body,
	}

	// Create upload options with credentials and default config
	options := &UploadOptions{
		Credentials: bc.credentials,
		Config:      getDefaultUploadConfig(),
	}

	// Create upload instance
	upload := NewUpload(bc.endpoint, uploadParams, options)

	// Set content type if provided
	if params.ContentType != "" {
		upload.contentType = params.ContentType
	}

	return upload
}

// extractBucketFromEndpoint attempts to extract bucket name from endpoint
// This is a simple implementation - may need adjustment based on actual endpoint format
func extractBucketFromEndpoint(endpoint string) string {
	// Remove protocol
	if strings.HasPrefix(endpoint, "https://") {
		endpoint = strings.TrimPrefix(endpoint, "https://")
	} else if strings.HasPrefix(endpoint, "http://") {
		endpoint = strings.TrimPrefix(endpoint, "http://")
	}

	// Extract first part as bucket name
	parts := strings.Split(endpoint, ".")
	if len(parts) > 0 {
		return parts[0]
	}

	return "default-bucket"
}
