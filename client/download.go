package client

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// GetObjectInput parameters for GetObject (AWS SDK-style).
type GetObjectInput struct {
	Bucket *string // S3 bucket name (required)
	Key    *string // S3 object key (required)

	// Range, if non-nil, requests a partial read. Use one of:
	//   "bytes=START-END"  — closed range
	//   "bytes=START-"     — start through EOF
	//   "bytes=-N"         — last N bytes
	// Mirrors the AWS SDK Range header.
	Range *string
}

// GetObjectOutput is the result of GetObject. Body MUST be closed by the
// caller — typically `defer out.Body.Close()`.
type GetObjectOutput struct {
	Body          io.ReadCloser
	ContentLength int64  // total bytes in Body (for ranges, the slice length)
	ContentRange  string // e.g. "bytes 100-199/1000" — empty for non-range
	ETag          string
	ContentType   string
	StatusCode    int // 200 OK or 206 Partial Content
}

// GetObject retrieves an object from the gateway.
//
// The Body is a streaming reader — read it sequentially or use io.Copy. For
// large objects, do NOT io.ReadAll unless you can hold it in memory.
func (s *S3Client) GetObject(ctx context.Context, input *GetObjectInput) (*GetObjectOutput, error) {
	if input == nil || input.Bucket == nil || input.Key == nil {
		return nil, fmt.Errorf("bucket and key are required")
	}

	endpoint := fmt.Sprintf("%s/%s/%s", s.endpoint, *input.Bucket, *input.Key)

	// resty's R().Get() buffers the body internally, which defeats streaming.
	// Drop down to its underlying *http.Client via DoRaw-style usage by
	// taking the Reader from SetDoNotParseResponse(true).
	req := s.httpClient.client.R().
		SetContext(ctx).
		SetDoNotParseResponse(true)

	if s.credentials.SessionToken != "" {
		req.SetHeader("Authorization", "Bearer "+s.credentials.SessionToken)
	}
	if input.Range != nil && *input.Range != "" {
		req.SetHeader("Range", *input.Range)
	}

	resp, err := req.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("get object request failed: %w", err)
	}

	status := resp.StatusCode()
	if status >= 400 {
		body := resp.RawBody()
		// Read+close the error body so the underlying conn returns to the
		// pool; bound the read to avoid pathological 1 GiB error pages.
		var snippet [4096]byte
		n, _ := io.ReadFull(io.LimitReader(body, int64(len(snippet))), snippet[:])
		_ = body.Close()
		return nil, fmt.Errorf("get object failed with status %d: %s",
			status, strings.TrimSpace(string(snippet[:n])))
	}

	out := &GetObjectOutput{
		Body:         resp.RawBody(),
		ContentRange: resp.Header().Get("Content-Range"),
		ETag:         resp.Header().Get("ETag"),
		ContentType:  resp.Header().Get("Content-Type"),
		StatusCode:   status,
	}
	if cl := resp.Header().Get("Content-Length"); cl != "" {
		if v, err := strconv.ParseInt(cl, 10, 64); err == nil {
			out.ContentLength = v
		}
	}
	return out, nil
}

// HeadObject returns metadata for an object without fetching the body.
// Mirrors the AWS HeadObject operation. Useful for existence checks before
// a conditional PUT.
func (s *S3Client) HeadObject(ctx context.Context, bucket, key string) (*GetObjectOutput, error) {
	endpoint := fmt.Sprintf("%s/%s/%s", s.endpoint, bucket, key)

	req := s.httpClient.client.R().SetContext(ctx)
	if s.credentials.SessionToken != "" {
		req.SetHeader("Authorization", "Bearer "+s.credentials.SessionToken)
	}

	resp, err := req.Head(endpoint)
	if err != nil {
		return nil, fmt.Errorf("head object request failed: %w", err)
	}
	if resp.StatusCode() >= 400 {
		return nil, fmt.Errorf("head object failed with status %d", resp.StatusCode())
	}

	out := &GetObjectOutput{
		ETag:        resp.Header().Get("ETag"),
		ContentType: resp.Header().Get("Content-Type"),
		StatusCode:  resp.StatusCode(),
	}
	if cl := resp.Header().Get("Content-Length"); cl != "" {
		if v, err := strconv.ParseInt(cl, 10, 64); err == nil {
			out.ContentLength = v
		}
	}
	return out, nil
}
