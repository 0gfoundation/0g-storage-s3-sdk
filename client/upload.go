package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/go-resty/resty/v2"
)

// Config represents the client configuration (AWS SDK-style)
type Config struct {
	Credentials *Credentials  // AWS-style credentials
	Region      string        // Region (for compatibility, not used in 0g-storage)
	Endpoint    string        // 0g-storage endpoint
	Config      *UploadConfig // 0g-storage specific configuration
}

// UploadConfig represents the 0g-storage specific upload configuration
type UploadConfig struct {
	// 0g-storage specific parameters
	Tags             string  `json:"tags"`             // X-0g-Tags (default: "0x")
	ExpectedReplica  uint    `json:"expectedReplica"`  // X-0g-Expected-Replica (default: 1)
	TaskSize         uint    `json:"taskSize"`         // X-0g-Task-Size (default: 10)
	FinalityRequired bool    `json:"finalityRequired"` // X-0g-Finality-Required (default: false)
	SkipTx           bool    `json:"skipTx"`           // X-0g-Skip-Tx (default: true)
	FastMode         bool    `json:"fastMode"`         // X-0g-Fast-Mode (default: true)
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

// PutObjectInput represents the parameters for uploading an object (AWS SDK-style)
type PutObjectInput struct {
	Bucket      *string   `json:"bucket"`      // S3 bucket name (required)
	Key         *string   `json:"key"`         // S3 object key (required)
	Body        io.Reader `json:"-"`           // Data to upload (required)
	ContentType *string   `json:"contentType"` // MIME type (optional)
	RequestID   *string   `json:"requestId"`   // X-Request-Id for idempotency (optional)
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
	Location   string   `json:"location"`   // S3-compatible location URL
}

// UploadJobResponse represents the async upload job response.
type UploadJobResponse struct {
	JobID  string       `json:"job_id"`
	Status string       `json:"status"`
	Error  string       `json:"error,omitempty"`
	Result UploadResult `json:"result,omitempty"`
	ETag   string       `json:"etag,omitempty"`
}

// S3Client represents the 0g-storage S3 client (AWS SDK-style)
type S3Client struct {
	httpClient  *HTTPClient
	credentials *Credentials
	config      *UploadConfig
	endpoint    string
}

// NewFromConfig creates a new S3Client from configuration (AWS SDK-style)
func NewFromConfig(cfg Config) *S3Client {
	uploadConfig := getDefaultUploadConfig()
	if cfg.Config != nil {
		uploadConfig = cfg.Config
	}

	credentials := &Credentials{}
	if cfg.Credentials != nil {
		credentials = cfg.Credentials
	}

	endpoint := cfg.Endpoint
	if endpoint == "" {
		endpoint = "http://localhost:8080" // Default endpoint
	}

	return &S3Client{
		httpClient:  NewHTTPClient(endpoint),
		credentials: credentials,
		config:      uploadConfig,
		endpoint:    endpoint,
	}
}

// Upload uploads an object to 0g-storage and polls until completion.
func (s *S3Client) Upload(ctx context.Context, input *PutObjectInput) (*UploadResult, error) {
	result, jobID, err := s.submitUpload(ctx, input)
	if err != nil {
		return nil, err
	}
	if jobID != "" {
		return s.PollUpload(ctx, jobID)
	}
	return result, nil
}

// UploadAsync submits an upload and returns a job ID without polling.
func (s *S3Client) UploadAsync(ctx context.Context, input *PutObjectInput) (string, error) {
	_, jobID, err := s.submitUpload(ctx, input)
	if err != nil {
		return "", err
	}
	if jobID == "" {
		return "", fmt.Errorf("upload completed synchronously")
	}
	return jobID, nil
}

func (s *S3Client) submitUpload(ctx context.Context, input *PutObjectInput) (*UploadResult, string, error) {
	if input.Bucket == nil || input.Key == nil || input.Body == nil {
		return nil, "", fmt.Errorf("bucket, key, and body are required")
	}

	// Read the body to get size for progress tracking
	data, err := io.ReadAll(input.Body)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read upload body: %w", err)
	}

	// Create the upload request
	endpoint := fmt.Sprintf("/%s/%s", *input.Bucket, *input.Key)

	// Create a resty request with custom headers
	req := s.httpClient.client.R().
		SetBody(data).
		SetResult(&UploadResult{}).
		SetContext(ctx)

	// Set authentication headers if credentials are provided
	if s.credentials.SessionToken != "" {
		req.SetHeader("Authorization", fmt.Sprintf("Bearer %s", s.credentials.SessionToken))
	}

	// Set Content-Type if specified
	if input.ContentType != nil && *input.ContentType != "" {
		req.SetHeader("Content-Type", *input.ContentType)
	}
	if input.RequestID != nil && *input.RequestID != "" {
		req.SetHeader("X-Request-Id", *input.RequestID)
	}

	// Set 0g-storage specific headers
	s.setUploadHeaders(req)

	// Perform the upload using PUT to localhost:8080
	resp, err := req.Put("http://localhost:8080" + endpoint)
	if err != nil {
		return nil, "", fmt.Errorf("upload request failed: %w", err)
	}

	if resp.StatusCode() >= 400 {
		return nil, "", fmt.Errorf("upload failed with status %d: %s", resp.StatusCode(), resp.String())
	}

	if resp.StatusCode() == 202 {
		var job UploadJobResponse
		if err := json.Unmarshal(resp.Body(), &job); err != nil {
			return nil, "", fmt.Errorf("failed to parse upload job response: %w", err)
		}
		if job.JobID == "" {
			return nil, "", fmt.Errorf("upload job response missing job_id")
		}
		return nil, job.JobID, nil
	}

	// Parse result
	result := resp.Result().(*UploadResult)
	if result == nil {
		return nil, "", fmt.Errorf("failed to parse upload response")
	}

	// Set AWS-compatible fields
	result.ETag = resp.Header().Get("ETag")
	result.Key = *input.Key
	result.Bucket = *input.Bucket
	result.DataSize = int64(len(data))
	result.Location = fmt.Sprintf("http://localhost:8080/%s/%s", *input.Bucket, *input.Key)

	return result, "", nil
}

// PollUpload polls a previously submitted upload job.
func (s *S3Client) PollUpload(ctx context.Context, jobID string) (*UploadResult, error) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("upload polling canceled: %w", ctx.Err())
		case <-ticker.C:
			resp, err := s.httpClient.client.R().
				SetContext(ctx).
				Get(s.endpoint + "/api/uploads/" + jobID)
			if err != nil {
				return nil, fmt.Errorf("upload status request failed: %w", err)
			}
			if resp.StatusCode() >= 400 {
				return nil, fmt.Errorf("upload status failed with status %d: %s", resp.StatusCode(), resp.String())
			}

			var job UploadJobResponse
			if err := json.Unmarshal(resp.Body(), &job); err != nil {
				return nil, fmt.Errorf("failed to parse upload status response: %w", err)
			}

			switch job.Status {
			case "running":
				continue
			case "failed":
				if job.Error == "" {
					return nil, fmt.Errorf("upload failed")
				}
				return nil, fmt.Errorf("upload failed: %s", job.Error)
			case "success":
				result := job.Result
				if result.Key == "" {
					return nil, fmt.Errorf("upload job missing result")
				}
				if result.ETag == "" && job.ETag != "" {
					result.ETag = job.ETag
				}
				if result.Key != "" && result.Bucket != "" {
					result.Location = fmt.Sprintf("http://localhost:8080/%s/%s", result.Bucket, result.Key)
				}
				return &result, nil
			default:
				return nil, fmt.Errorf("unknown upload status: %s", job.Status)
			}
		}
	}
}

// setUploadHeaders sets the 0g-storage specific headers
func (s *S3Client) setUploadHeaders(req *resty.Request) {
	if s.config.Tags != "" {
		req.SetHeader("X-0g-Tags", s.config.Tags)
	}
	if s.config.ExpectedReplica > 0 {
		req.SetHeader("X-0g-Expected-Replica", strconv.FormatUint(uint64(s.config.ExpectedReplica), 10))
	}
	if s.config.TaskSize > 0 {
		req.SetHeader("X-0g-Task-Size", strconv.FormatUint(uint64(s.config.TaskSize), 10))
	}
	req.SetHeader("X-0g-Finality-Required", strconv.FormatBool(s.config.FinalityRequired))
	req.SetHeader("X-0g-Skip-Tx", strconv.FormatBool(s.config.SkipTx))
	if s.config.Fee > 0 {
		req.SetHeader("X-0g-Fee", strconv.FormatFloat(s.config.Fee, 'f', -1, 64))
	}
	if s.config.Nonce > 0 {
		req.SetHeader("X-0g-Nonce", strconv.FormatUint(uint64(s.config.Nonce), 10))
	}
	if s.config.MaxGasPrice > 0 {
		req.SetHeader("X-0g-Max-Gas-Price", strconv.FormatUint(uint64(s.config.MaxGasPrice), 10))
	}
	if s.config.NRetries > 0 {
		req.SetHeader("X-0g-N-Retries", strconv.Itoa(s.config.NRetries))
	}
	if s.config.Step > 0 {
		req.SetHeader("X-0g-Step", strconv.FormatInt(s.config.Step, 10))
	}
	if s.config.Method != "" {
		req.SetHeader("X-0g-Method", s.config.Method)
	}
	req.SetHeader("X-0g-Full-Trusted", strconv.FormatBool(s.config.FullTrusted))
	req.SetHeader("X-0g-Fast-Mode", strconv.FormatBool(s.config.FastMode))
	if s.config.FragmentSize > 0 {
		req.SetHeader("X-0g-Fragment-Size", strconv.FormatInt(s.config.FragmentSize, 10))
	}
	if s.config.Routines > 0 {
		req.SetHeader("X-0g-Routines", strconv.Itoa(s.config.Routines))
	}
	if s.config.Timeout > 0 {
		req.SetHeader("X-0g-Timeout-Seconds", strconv.Itoa(s.config.Timeout))
	}
	if s.config.Indexer != "" {
		req.SetHeader("X-0g-Indexer", s.config.Indexer)
	}
}

// getDefaultUploadConfig returns default upload configuration matching server defaults
func getDefaultUploadConfig() *UploadConfig {
	return &UploadConfig{
		Tags:             "0x",
		ExpectedReplica:  1,
		TaskSize:         10,
		FinalityRequired: true,
		SkipTx:           true,
		FastMode:         true,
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
		Indexer:          "https://indexer-storage-testnet-turbo.0g.ai",
	}
}
