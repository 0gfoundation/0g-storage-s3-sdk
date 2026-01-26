package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// s3 client for coomparison
func main() {
	// -------- EDIT THESE --------
	bucket := ""
	region := "us-west-2"
	localFile := "examples/bucket-client/test-file.txt"
	key := filepath.Base(localFile) // object key in bucket
	// ----------------------------

	// Load AWS config (reads env/credentials file)
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion(region),
	)

	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Create S3 client
	client := s3.NewFromConfig(cfg)

	// Open local file
	f, err := os.Open(localFile)
	if err != nil {
		log.Fatalf("failed to open file %q: %v", localFile, err)
	}
	defer f.Close()

	uploader := manager.NewUploader(client)

	fmt.Printf("Uploading %s to s3://%s/%s\n", localFile, bucket, key)

	result, err := uploader.Upload(context.Background(), &s3.PutObjectInput{
		Bucket: &bucket,
		Key:    &key,
		Body:   f,
	})
	if err != nil {
		log.Fatalf("upload failed: %v", err)
	}

	fmt.Println("Upload success!")
	fmt.Println("Result: ", result)
}
