package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/0gfoundation/0g-storage-s3-sdk/client"
	"github.com/ethereum/go-ethereum/crypto"
)

// signMessage signs a message using an Ethereum private key
func signMessage(message string, privateKey *ecdsa.PrivateKey) (string, error) {
	// Hash the message according to Ethereum's personal_sign method
	hash := crypto.Keccak256Hash([]byte(fmt.Sprintf("\x19Ethereum Signed Message:\n%d%s", len(message), message)))

	// Sign the hash
	signature, err := crypto.Sign(hash.Bytes(), privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign: %w", err)
	}

	// Adjust v for Ethereum compatibility (add 27 to recovery ID)
	if signature[64] < 27 {
		signature[64] += 27
	}

	return fmt.Sprintf("0x%x", signature), nil
}

// createTestWallet creates a test wallet from a private key string
func createTestWallet() (*ecdsa.PrivateKey, string, error) {
	// Example private key - NEVER use this in production!
	// This is a test key from common Ethereum test suites
	privateKeyHex := os.Getenv("PRIVATE_KEY")
	if privateKeyHex == "" {
		return nil, "", fmt.Errorf("PRIVATE_KEY is not set")
	}

	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, "", fmt.Errorf("failed to parse private key: %w", err)
	}

	// Get the Ethereum address from the private key
	address := crypto.PubkeyToAddress(privateKey.PublicKey).Hex()

	return privateKey, address, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main() {
	// Create a new client
	serverEndpoint := getEnv("STORAGE_SERVER_ENDPOINT", "http://localhost:8080")
	c := client.New(serverEndpoint)

	fmt.Println("=== 0G Storage S3 Authentication Example ===")
	fmt.Println("⚠️  WARNING: This example uses a test private key - DO NOT use in production!")

	// Step 0: Create test wallet
	fmt.Println("\n0. Creating test wallet...")
	privateKey, address, err := createTestWallet()
	if err != nil {
		log.Fatalf("Failed to create test wallet: %v", err)
	}
	fmt.Printf("   ✓ Test wallet address: %s\n", address)

	// Optional: fund payment vault for uploads (testnet)
	rpcURL := getEnv("RPC_URL", "")
	privateKeyHex := getEnv("PRIVATE_KEY", "")
	vaultAddress := getEnv("PAYMENT_VAULT_ADDRESS", "")
	fundAmountWei := "" // set when running this script
	if rpcURL != "" && privateKeyHex != "" && fundAmountWei != "" {
		amountWei, ok := new(big.Int).SetString(fundAmountWei, 10)
		if !ok {
			log.Fatalf("Invalid FUND_AMOUNT_WEI: %s", fundAmountWei)
		}
		txHash, err := client.FundPaymentVault(context.Background(), rpcURL, privateKeyHex, vaultAddress, address, amountWei)
		if err != nil {
			log.Fatalf("Failed to fund payment vault: %v", err)
		}
		fmt.Printf("   ✓ Payment vault funded, tx: %s\n", txHash.Hex())
	}

	// Step 1: Get a nonce for signing
	fmt.Println("\n1. Getting nonce from server...")
	nonce, err := c.Auth.GetNonce()
	if err != nil {
		log.Fatalf("Failed to get nonce: %v", err)
	}
	fmt.Printf("   ✓ Received nonce: %s\n", nonce.Nonce)

	// Step 2: Create SIWE message
	fmt.Println("\n2. Creating SIWE message...")
	uri := "https://example.com"

	messageText, err := c.SIWEUtils.CreateAndFormatSIWEMessage(
		client.DefaultDomain, // "0g-storage-s3-server"
		address,
		uri,
		nonce.Nonce,
		client.DefaultChainID,
	)
	if err != nil {
		log.Fatalf("Failed to create SIWE message: %v", err)
	}

	fmt.Printf("   ✓ SIWE Message created:\n%s\n", messageText)

	// Step 3: Sign the message with the private key
	fmt.Println("\n3. Signing message with private key...")
	signature, err := signMessage(messageText, privateKey)
	if err != nil {
		log.Fatalf("Failed to sign message: %v", err)
	}
	fmt.Printf("   ✓ Message signed: %s\n", signature)

	// Step 4: Verify signature locally (optional validation)
	fmt.Println("\n4. Verifying signature locally...")
	verifiedMsg, err := c.SIWEUtils.VerifyMessage(messageText, signature)
	if err != nil {
		log.Printf("   ⚠️ Local verification failed: %v", err)
	} else {
		fmt.Printf("   ✓ Local verification successful! Address: %s\n", verifiedMsg.GetAddress())
	}

	// Step 5: Send to server for authentication
	fmt.Println("\n5. Authenticating with server...")
	result, err := c.Auth.VerifySignature(messageText, signature)
	if err != nil {
		log.Fatalf("Failed to verify signature with server: %v", err)
	}

	fmt.Println("\n✅ Authentication successful!")
	fmt.Printf("Access Key ID:     %s\n", result.AccessKeyID)
	fmt.Printf("Secret Access Key: %s\n", result.SecretAccessKey)
	fmt.Printf("Session Token:     %s\n", result.SessionToken)
	fmt.Printf("Access Bucket:     %s\n", result.AccessBucket)
	fmt.Printf("Folder Path:       %s\n", result.FolderPath)
	fmt.Printf("Expiration:        %d\n", result.Expiration)

	// Step 6: Set session token for future authenticated requests
	c.Auth.SetSessionToken(result.SessionToken)
	fmt.Println("\n✅ Session token set for future authenticated requests")
	fmt.Println("\nYou can now use these credentials for S3 operations or uploads!")
}
