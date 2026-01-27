package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/0gfoundation/0g-storage-s3-sdk/client"
)

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main() {
	// -------- SETTINGS (edit these) --------
	bucket := getEnv("BUCKET", "")
	region := getEnv("REGION", "us-east-1")
	localFile := "examples/bucket-client/test-file.txt" // set when running this script
	objectKey := filepath.Base(localFile)
	//----------------------------------------

	// 1) Load credentials from auth process (equivalent to AWS_ACCESS_KEY_ID, etc.)
	credentials := &client.Credentials{
		AccessKeyID:     getEnv("ACCESS_KEY_ID", ""),
		SecretAccessKey: getEnv("SECRET_ACCESS_KEY", ""),
		SessionToken:    getEnv("SESSION_TOKEN", ""),
	}

	// 2) Create config (AWS SDK-style)
	cfg := client.Config{
		Credentials: credentials,
		Region:      region,
		Endpoint:    getEnv("STORAGE_SERVER_ENDPOINT", "http://localhost:8080"), // 0g-storage server endpoint
		Config:      nil,                                                        // Use default 0g-storage config
	}

	// 3) Create S3 Compatible 0G Storage client
	zgClient := client.NewFromConfig(cfg)

	// 4) Read the file
	fileBuffer, err := os.ReadFile(localFile)
	if err != nil {
		log.Fatalf("failed to read file: %v", err)
	}

	fmt.Println("Uploading to 0G Storage...")

	// 5) Upload the file (AWS SDK-style)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	jobID, err := zgClient.UploadAsync(ctx, &client.PutObjectInput{
		Bucket: &bucket,
		Key:    &objectKey,
		Body:   strings.NewReader(string(fileBuffer)),
	})

	if err != nil {
		log.Fatalf("failed to upload file: %v", err)
	}

	fmt.Printf("Upload submitted! Job ID: %s\n", jobID)
	fmt.Println("Polling upload status...")
	result, err := zgClient.PollUpload(ctx, jobID)
	if err != nil {
		log.Fatalf("failed to poll upload status: %v", err)
	}

	fmt.Println("Upload success!")
	fmt.Println("Result: ", result)
}
