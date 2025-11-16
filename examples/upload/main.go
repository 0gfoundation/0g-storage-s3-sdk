package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/0gfoundation/0g-storage-s3-sdk/client"
)

func main() {
	// Example usage of the 0g-storage S3 Upload client (AWS SDK-style)

	// Create client credentials (from authentication process)
	credentials := &client.Credentials{
		AccessKeyID:     "AKIA...",
		SecretAccessKey: "secret...",
		SessionToken:    "token...",
	}

	// Configure 0g-storage specific parameters
	uploadConfig := &client.UploadConfig{
		Tags:             "0x",
		ExpectedReplica:  1,
		TaskSize:         10,
		FinalityRequired: false,
		SkipTx:           true,  // Set to false for production uploads with cost
		Fee:              0.001, // ETH/token amount for upload cost (when SkipTx=false)
		Nonce:            0,
		MaxGasPrice:      0,
		NRetries:         3,
		Step:             15,
		Method:           "min",
		FullTrusted:      true,
		FragmentSize:     4 * 1024 * 1024 * 1024, // 4GB
		Routines:         8,
		Timeout:          300, // 5 minutes
		Indexer:          "https://indexer-storage-turbo.0g.ai",
	}

	// Setup upload parameters
	bucket := "my-bucket"
	key := "path/to/my-file.txt"
	body := strings.NewReader("Hello, 0g Storage!")

	// Create upload params
	params := client.UploadParams{
		Bucket: bucket,
		Key:    key,
		Body:   body,
	}

	// Create upload options
	options := &client.UploadOptions{
		Credentials:       credentials,
		Config:            uploadConfig,
		QueueSize:         4,               // Concurrency configuration (future use)
		PartSize:          1024 * 1024 * 5, // 5MB parts (future multipart support)
		LeavePartsOnError: false,           // Clean up on error (future use)
	}

	// Create upload instance (AWS SDK-style)
	upload := client.NewUpload("https://your-0g-s3-server.com", params, options)

	// Set up progress monitoring (AWS SDK-style event listener)
	upload.On("httpUploadProgress", func(progress interface{}) {
		p := progress.(client.UploadProgress)
		percentage := float64(p.Loaded) / float64(p.Total) * 100
		fmt.Printf("Upload progress: %.2f%% (%d/%d bytes)\n", percentage, p.Loaded, p.Total)
	})

	// Perform the upload
	fmt.Println("Starting upload...")
	result, err := upload.Done()
	if err != nil {
		log.Fatalf("Upload failed: %v", err)
	}

	// Display results
	fmt.Printf("Upload completed successfully!\n")
	fmt.Printf("Status: %s\n", result.Status)
	fmt.Printf("Transaction Hashes: %v\n", result.TxHashes)
	fmt.Printf("Bucket: %s\n", result.Bucket)
	fmt.Printf("Key: %s\n", result.Key)
	fmt.Printf("Data Size: %d bytes\n", result.DataSize)
	fmt.Printf("Upload Cost: %s wei\n", result.UploadCost)
	fmt.Printf("Merkle Roots: %v\n", result.Roots)
	fmt.Printf("ETag: %s\n", result.ETag)
}

// Example with production settings (SkipTx=false, with fee estimation)
func productionUploadExample() {
	// For production uploads with blockchain transaction
	uploadConfig := &client.UploadConfig{
		Tags:             "0x",
		ExpectedReplica:  3, // Higher replication for production
		TaskSize:         10,
		FinalityRequired: true,  // Wait for finality
		SkipTx:           false, // Submit to blockchain (costs money)
		Fee:              0.1,   // Fee in ETH/tokens (must be >= estimated fee)
		Nonce:            0,
		MaxGasPrice:      20000000000, // 20 gwei
		NRetries:         5,
		Step:             15,
		Method:           "min",
		FullTrusted:      true,
		FragmentSize:     1 * 1024 * 1024 * 1024, // 1GB chunks for large files
		Routines:         16,                     // More parallelism
		Timeout:          1800,                   // 30 minutes for large uploads
		Indexer:          "https://indexer-storage-turbo.0g.ai",
	}

	// Create production upload
	params := client.UploadParams{
		Bucket: "production-bucket",
		Key:    "important-file.zip",
		Body:   strings.NewReader("Production data..."),
	}

	options := &client.UploadOptions{
		Config: uploadConfig,
	}

	_ = client.NewUpload("https://production-0g-s3-server.com", params, options)

	fmt.Println("Production upload configuration ready")
	fmt.Printf("Upload instance created for %s/%s\n", params.Bucket, params.Key)
	// result, _ := upload.Done() // Uncomment to perform actual upload
}

// Example with minimal configuration (uses server defaults)
func simpleUploadExample() {
	// Minimal configuration - server will use defaults
	params := client.UploadParams{
		Bucket: "my-bucket",
		Key:    "simple-file.txt",
		Body:   strings.NewReader("Simple upload test"),
	}

	// No config provided - will use defaults
	upload := client.NewUpload("https://your-0g-s3-server.com", params, nil)

	result, err := upload.Done()
	if err != nil {
		log.Fatalf("Simple upload failed: %v", err)
	}

	fmt.Printf("Simple upload completed: %s\n", result.Status)
}
