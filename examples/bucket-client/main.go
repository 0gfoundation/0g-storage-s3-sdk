package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/0gfoundation/0g-storage-s3-sdk/client"
)

func main() {
	// -------- SETTINGS (edit these) --------
	bucket := ""
	region := "us-east-1"
	localFile := "examples/bucket-client/test-file.txt"
	objectKey := filepath.Base(localFile)
	//----------------------------------------

	// 1) Load credentials from auth process (equivalent to AWS_ACCESS_KEY_ID, etc.)
	credentials := &client.Credentials{
		AccessKeyID:     "",
		SecretAccessKey: "",
		SessionToken:    "",
	}

	// 2) Create config (AWS SDK-style)
	cfg := client.Config{
		Credentials: credentials,
		Region:      region,
		Endpoint:    "http://localhost:8080", // 0g-storage server endpoint
		Config:      nil,                     // Use default 0g-storage config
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
	result, err := zgClient.Upload(context.Background(), &client.PutObjectInput{
		Bucket: &bucket,
		Key:    &objectKey,
		Body:   strings.NewReader(string(fileBuffer)),
	})

	if err != nil {
		log.Fatalf("failed to upload file: %v", err)
	}

	fmt.Println("Upload success!")
	fmt.Println("Result: ", result)
}
