package main

import (
	"fmt"
	"log"

	"github.com/0gfoundation/0g-storage-s3-sdk/client"
)

func main() {
	// Create a new client
	c := client.New("http://localhost:8080")

	fmt.Println("=== 0G Storage S3 Authentication Example ===")

	// Step 1: Get a nonce for signing
	fmt.Println("\n1. Getting nonce from server...")
	nonce, err := c.Auth.GetNonce()
	if err != nil {
		log.Fatalf("Failed to get nonce: %v", err)
	}
	fmt.Printf("   ✓ Received nonce: %s\n", nonce.Nonce)

	// Step 2: Create SIWE message
	fmt.Println("\n2. Creating SIWE message...")

	// Replace with your actual values
	address := "0x742d35Cc6632C0532c718C49d6C0E79De21BC0e8" // Example address
	uri := "https://your-app.com"

	// Option 1: Use server defaults (recommended)
	messageText, err := c.SIWEUtils.CreateAndFormatSIWEMessage(
		client.DefaultDomain, // "0g-storage-s3-server"
		address,
		uri,
		nonce.Nonce,
		client.DefaultChainID, // 1 (Ethereum mainnet)
	)
	if err != nil {
		log.Fatalf("Failed to create SIWE message: %v", err)
	}

	// Option 2: Generate nonce using SDK utility
	// clientNonce, err := c.SIWEUtils.GenerateNonce()
	// if err != nil {
	//     log.Fatalf("Failed to generate nonce: %v", err)
	// }
	// messageText, err := c.SIWEUtils.CreateAndFormatSIWEMessage(client.DefaultDomain, address, uri, clientNonce, client.DefaultChainID)
	// if err != nil {
	//     log.Fatalf("Failed to create SIWE message: %v", err)
	// }

	fmt.Printf("   ✓ SIWE Message to sign:\n%s\n", messageText)

	// Step 3: Instructions for signing
	fmt.Println("\n3. Next steps to complete authentication:")
	fmt.Println("   a) Copy the SIWE message above")
	fmt.Println("   b) Sign it with your Ethereum wallet (MetaMask, ethers.js, etc.)")
	fmt.Println("   c) Replace 'your-signature-here' below with the actual signature")

	// Step 4: Verify signature (commented out - user needs to provide real signature)
	fmt.Println("\n4. Verifying signature (example with placeholder)...")

	// Replace with actual signature to test
	exampleSignature := "0x..." // Replace with your actual signature

	if exampleSignature == "0x..." {
		fmt.Println("   ⚠️  Example signature placeholder detected")
		fmt.Println("   To complete the example, replace 'exampleSignature' with a real signature")
		return
	}

	// When you have a real signature, you can also verify it locally:
	/*
		verifiedMsg, err := c.SIWEUtils.VerifyMessage(messageText, exampleSignature)
		if err != nil {
			log.Printf("Local verification failed: %v", err)
		} else {
			log.Printf("Local verification successful! Address: %s", verifiedMsg.Address)
		}

		// Then send to server for authentication
		result, err := c.Auth.VerifySignature(messageText, exampleSignature)
			if err != nil {
				log.Fatalf("Failed to verify signature: %v", err)
			}

			fmt.Println("\n✓ Authentication successful!")
			fmt.Printf("Access Key ID:     %s\n", result.AccessKeyID)
			fmt.Printf("Secret Access Key: %s\n", result.SecretAccessKey)
			fmt.Printf("Session Token:     %s\n", result.SessionToken)
			fmt.Printf("Access Bucket:     %s\n", result.AccessBucket)
			fmt.Printf("Folder Path:       %s\n", result.FolderPath)
			fmt.Printf("Token:            %s\n", result.Token)
			fmt.Printf("Expiration:       %d\n", result.Expiration)

			// Set session token for future authenticated requests
			c.Auth.SetSessionToken(result.SessionToken)
			fmt.Println("\n✓ Session token set for future authenticated requests")
	*/
}
