package client

import (
	"fmt"
	"strings"
	"testing"
)

func TestSIWEUtils_GenerateNonce(t *testing.T) {
	utils := NewSIWEUtils()

	nonce1, err := utils.GenerateNonce()
	if err != nil {
		t.Fatalf("GenerateNonce failed: %v", err)
	}

	nonce2, err := utils.GenerateNonce()
	if err != nil {
		t.Fatalf("GenerateNonce failed: %v", err)
	}

	if nonce1 == nonce2 {
		t.Error("GenerateNonce should produce unique values")
	}

	if len(nonce1) != 32 { // 16 bytes * 2 hex chars
		t.Errorf("Expected nonce length 32, got %d", len(nonce1))
	}
}

func TestSIWEUtils_ParseMessage(t *testing.T) {
	utils := NewSIWEUtils()

	// Create a valid SIWE message first using the SDK
	domain := "example.com"
	address := "0x742d35Cc6632C0532c718C49d6C0E79De21BC0e8"
	uri := "https://example.com"
	nonce := "1234567890abcdef1234567890abcdef" // 16 bytes (32 hex chars)
	chainID := 1

	// Create and format a valid message
	msg, err := utils.CreateSIWEMessage(domain, address, uri, nonce, chainID)
	fmt.Println("msg is", msg.GetNonce())

	if err != nil {
		t.Fatalf("Failed to create SIWE message: %v", err)
	}

	// messageText := utils.FormatSIWEMessage(msg)

	// Now parse the formatted message
	parsedMsg, err := utils.ParseMessage(msg.String())
	if err != nil {
		t.Fatalf("ParseMessage failed: %v\nMessage text:\n%s", err, msg.String())
	}

	// Test by checking the formatted output since fields are unexported
	formatted := utils.FormatSIWEMessage(parsedMsg)

	if !strings.Contains(formatted, "example.com") {
		t.Error("Expected parsed message to contain domain 'example.com'")
	}

	if !strings.Contains(strings.ToLower(formatted), strings.ToLower("0x742d35Cc6632C0532c718C49d6C0E79De21BC0e8")) {
		t.Error("Expected parsed message to contain address '0x742d35Cc6632C0532c718C49d6C0E79De21BC0e8' (case-insensitive)")
	}
}
