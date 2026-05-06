package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestGetObject_FullFile spins up an httptest server that mimics the
// gateway's GET handler and verifies the SDK's GetObject parses headers
// and body correctly.
func TestGetObject_FullFile(t *testing.T) {
	body := "hello-from-test-server"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("got method %s, want GET", r.Method)
		}
		if r.URL.Path != "/buk/key.txt" {
			t.Errorf("got path %s", r.URL.Path)
		}
		w.Header().Set("ETag", `"deadbeef"`)
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Length", "22")
		w.Header().Set("Accept-Ranges", "bytes")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, body)
	}))
	defer srv.Close()

	c := NewFromConfig(Config{Endpoint: srv.URL})
	out, err := c.GetObject(context.Background(), &GetObjectInput{
		Bucket: ptr("buk"),
		Key:    ptr("key.txt"),
	})
	if err != nil {
		t.Fatalf("GetObject: %v", err)
	}
	defer out.Body.Close()

	if out.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", out.StatusCode)
	}
	if out.ETag != `"deadbeef"` {
		t.Errorf("ETag = %q", out.ETag)
	}
	if out.ContentLength != 22 {
		t.Errorf("ContentLength = %d, want 22", out.ContentLength)
	}

	got, err := io.ReadAll(out.Body)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if string(got) != body {
		t.Errorf("body = %q, want %q", got, body)
	}
}

// TestGetObject_RangeRead verifies the Range header is forwarded and 206 is
// surfaced through the output struct.
func TestGetObject_RangeRead(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Range"); got != "bytes=5-9" {
			t.Errorf("Range header = %q, want bytes=5-9", got)
		}
		w.Header().Set("ETag", `"e1"`)
		w.Header().Set("Content-Range", "bytes 5-9/26")
		w.Header().Set("Content-Length", "5")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = io.WriteString(w, "56789")
	}))
	defer srv.Close()

	c := NewFromConfig(Config{Endpoint: srv.URL})
	out, err := c.GetObject(context.Background(), &GetObjectInput{
		Bucket: ptr("b"),
		Key:    ptr("k"),
		Range:  ptr("bytes=5-9"),
	})
	if err != nil {
		t.Fatalf("GetObject: %v", err)
	}
	defer out.Body.Close()

	if out.StatusCode != http.StatusPartialContent {
		t.Errorf("StatusCode = %d, want 206", out.StatusCode)
	}
	if out.ContentRange != "bytes 5-9/26" {
		t.Errorf("ContentRange = %q", out.ContentRange)
	}
	if out.ContentLength != 5 {
		t.Errorf("ContentLength = %d, want 5", out.ContentLength)
	}
	got, _ := io.ReadAll(out.Body)
	if string(got) != "56789" {
		t.Errorf("body = %q", got)
	}
}

// TestGetObject_NotFound surfaces a 404 as a plain error with the snippet.
func TestGetObject_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Not Found", http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewFromConfig(Config{Endpoint: srv.URL})
	_, err := c.GetObject(context.Background(), &GetObjectInput{
		Bucket: ptr("b"),
		Key:    ptr("missing"),
	})
	if err == nil {
		t.Fatal("expected error on 404")
	}
	if !strings.Contains(err.Error(), "404") {
		t.Errorf("error = %v; want contains 404", err)
	}
}

// TestHeadObject pings the same path with HEAD; body is not consumed.
func TestHeadObject(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead {
			t.Errorf("method = %s, want HEAD", r.Method)
		}
		w.Header().Set("ETag", `"abc"`)
		w.Header().Set("Content-Length", "1234")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewFromConfig(Config{Endpoint: srv.URL})
	out, err := c.HeadObject(context.Background(), "b", "k")
	if err != nil {
		t.Fatalf("HeadObject: %v", err)
	}
	if out.ETag != `"abc"` || out.ContentLength != 1234 {
		t.Errorf("got %+v", out)
	}
}

func ptr(s string) *string { return &s }
