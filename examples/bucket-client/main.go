package main

import (
	"fmt"
	"log"
	"os"
	"path"
	"strings"

	"github.com/0gfoundation/0g-storage-s3-sdk/client"
)

func main() {
	// Example matching the TypeScript SDK pattern exactly

	// --- Step 1: Setup credentials (from auth process) ---
	verifyResult := struct {
		accessKeyId     string
		secretAccessKey string
		sessionToken    string
		folderPath      string
	}{
		accessKeyId:     "AKIA...",
		secretAccessKey: "secret...",
		sessionToken:    "token...",
		folderPath:      "uploads",
	}

	// --- Step 2: Create BucketClient ---
	bucketCli := client.NewBucketClient(client.BucketClientConfig{
		AccessKeyID:     verifyResult.accessKeyId,
		SecretAccessKey: verifyResult.secretAccessKey,
		SessionToken:    verifyResult.sessionToken,
		Endpoint:        "http://localhost:8080", // main endpoint
	})

	// --- Step 3: Upload file ---
	filePath := "./test-file.txt"
	fileBuffer, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}
	fileName := path.Base(filePath)
	key := fmt.Sprintf("%s/%s", verifyResult.folderPath, fileName)

	fmt.Printf("Uploading %s to bucket path: %s\n", fileName, key)

	// Create upload with TypeScript SDK-style parameters
	uploadResult := bucketCli.Upload(client.BucketUploadParams{
		Key:         key,
		Body:        strings.NewReader(string(fileBuffer)),
		ContentType: "text/plain",
	})

	// Execute upload and get response (matches TypeScript SDK pattern)
	response, err := uploadResult.Done()
	if err != nil {
		log.Fatalf("Upload failed: %v", err)
	}

	// Display results
	fmt.Printf("Upload completed successfully!\n")
	fmt.Printf("Status: %s\n", response.Status)
	fmt.Printf("Key: %s\n", response.Key)
	fmt.Printf("ETag: %s\n", response.ETag)
}
