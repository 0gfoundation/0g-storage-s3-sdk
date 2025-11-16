package client

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthClient_GetNonce(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/auth/getNonce" {
			t.Errorf("Expected path /api/auth/getNonce, got %s", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"nonce":"1234567890abcdef1234567890abcdef"}`))
	}))
	defer server.Close()

	// Create client and test
	client := NewAuthClient(server.URL)
	result, err := client.GetNonce()

	if err != nil {
		t.Fatalf("GetNonce failed: %v", err)
	}

	if result.Nonce != "1234567890abcdef1234567890abcdef" {
		t.Errorf("Expected nonce '1234567890abcdef1234567890abcdef', got '%s'", result.Nonce)
	}
}

func TestAuthClient_VerifySignature(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/auth/verifySignature" {
			t.Errorf("Expected path /api/auth/verifySignature, got %s", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"accessKeyId": "test-access-key",
			"secretAccessKey": "test-secret-key",
			"sessionToken": "test-session-token",
			"expiration": 1234567890,
			"accessBucket": "test-bucket",
			"folderPath": "/test/path",
			"token": "test-token"
		}`))
	}))
	defer server.Close()

	// Create client and test
	client := NewAuthClient(server.URL)
	result, err := client.VerifySignature("test-message", "test-signature")

	if err != nil {
		t.Fatalf("VerifySignature failed: %v", err)
	}

	if result.AccessKeyID != "test-access-key" {
		t.Errorf("Expected AccessKeyID 'test-access-key', got '%s'", result.AccessKeyID)
	}

	if result.SecretAccessKey != "test-secret-key" {
		t.Errorf("Expected SecretAccessKey 'test-secret-key', got '%s'", result.SecretAccessKey)
	}

	if result.SessionToken != "test-session-token" {
		t.Errorf("Expected SessionToken 'test-session-token', got '%s'", result.SessionToken)
	}

	if result.AccessBucket != "test-bucket" {
		t.Errorf("Expected AccessBucket 'test-bucket', got '%s'", result.AccessBucket)
	}
}

func TestAuthClient_ErrorHandling(t *testing.T) {
	// Create a test server that returns an error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("Unauthorized"))
	}))
	defer server.Close()

	// Create client and test error handling
	client := NewAuthClient(server.URL)

	_, err := client.GetNonce()
	if err == nil {
		t.Error("Expected error for unauthorized response, got nil")
	}

	_, err = client.VerifySignature("test", "test")
	if err == nil {
		t.Error("Expected error for unauthorized response, got nil")
	}
}
