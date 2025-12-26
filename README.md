# 0G Storage S3 SDK

A Go SDK for interacting with 0G Storage through an S3-compatible API, featuring SIWE (Sign-In With Ethereum) authentication and AWS SDK-style upload interface.

## Features

- **SIWE Authentication** - Secure wallet-based authentication using Ethereum signatures
- **AWS SDK-style API** - Familiar interface matching AWS S3 SDK patterns
- **Direct Upload** - Synchronous uploads with context support
- **Configurable** - Extensive 0G storage-specific configuration options

## Quick Start

### 1. Authentication Flow

First, authenticate using SIWE (Sign-In With Ethereum):

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/0gfoundation/0g-storage-s3-sdk/client"
)

func main() {
    // Create client
    c := client.New(server_endpoint)
    
    // Step 1: Get nonce
    nonceResp, err := c.Auth.GetNonce(user_address)
    if err != nil {
        log.Fatal(err)
    }
    
    // Step 2: Create SIWE message
    message := c.SIWEUtils.CreateMessage(client.SIWEMessageParams{
        Domain:    "default",
        Address:   user_address,
        Statement: "Sign in to 0G Storage",
        URI:       "http://localhost",
        Version:   "1",
        ChainID:   1,
        Nonce:     nonceResp.Nonce,
    })
    
    // Step 3: Sign message with your wallet (private key)
    privateKey := "your-private-key-hex"
    signature, err := c.SIWEUtils.SignMessage(message, privateKey)
    if err != nil {
        log.Fatal(err)
    }
    
    // Step 4: Verify signature and get credentials
    verifyResp, err := c.Auth.VerifySignature(client.VerifySignatureRequest{
        Message:   message,
        Signature: signature,
    })
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Authentication successful!\n")
    fmt.Printf("Access Key: %s\n", verifyResp.AccessKeyID)
    fmt.Printf("Session Token: %s\n", verifyResp.SessionToken)
}
```

### 2. Upload Files

After authentication, use the AWS SDK-style API for uploads:

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "strings"
    
    "github.com/0gfoundation/0g-storage-s3-sdk/client"
)

func main() {
    // Configure credentials from auth step
    credentials := &client.Credentials{
        AccessKeyID:     "your-access-key-from-auth",
        SecretAccessKey: "your-secret-key-from-auth", 
        SessionToken:    "your-session-token-from-auth",
    }
    
    // Create S3-style config
    cfg := client.Config{
        Credentials: credentials,
        Region:      "us-east-1",
        Endpoint:    server_endpoint,
        Config:      nil, // Use default 0G storage settings
    }
    
    // Create S3 client (AWS SDK-style)
    s3Client := client.NewFromConfig(cfg)
    
    // Read file
    fileContent := "Hello, 0G Storage!"
    bucket := "my-bucket"
    key := "test-file.txt"
    
    // Upload (AWS SDK-style)
    result, err := s3Client.PutObject(context.TODO(), &client.PutObjectInput{
        Bucket: &bucket,
        Key:    &key,
        Body:   strings.NewReader(fileContent),
    })
    if err != nil {
        log.Fatalf("Upload failed: %v", err)
    }
    
    fmt.Println("Upload successful!")
    fmt.Printf("Location: %s\n", result.Location)
    fmt.Printf("ETag: %s\n", result.ETag)
    fmt.Printf("Transaction Hashes: %v\n", result.TxHashes)
}
```

## Configuration Options

### 0G Storage Specific Settings

The SDK supports extensive 0G storage configuration through the `UploadConfig` struct:

```go
config := &client.UploadConfig{
    Tags:             "0x",                    // X-0g-Tags
    ExpectedReplica:  1,                       // X-0g-Expected-Replica  
    TaskSize:         10,                      // X-0g-Task-Size
    FinalityRequired: true,                    // X-0g-Finality-Required
    SkipTx:           false,                   // X-0g-Skip-Tx (false = submit to blockchain)
    Fee:              0.01,                    // X-0g-Fee (in ETH/tokens)
    Indexer:          "https://indexer-storage-testnet-turbo.0g.ai", // X-0g-Indexer
    // ... more options available
}

cfg := client.Config{
    Credentials: credentials,
    Config:      config, // Pass custom config
}
```

## API Reference

### Authentication

- `c.Auth.GetNonce(address)` - Get nonce for SIWE
- `c.SIWEUtils.CreateMessage(params)` - Create SIWE message
- `c.SIWEUtils.SignMessage(message, privateKey)` - Sign message
- `c.Auth.VerifySignature(request)` - Verify and get credentials

### Upload

- `client.NewFromConfig(cfg)` - Create S3 client
- `s3Client.PutObject(ctx, input)` - Upload object (AWS SDK-style)

### Data Structures

```go
type Credentials struct {
    AccessKeyID     string
    SecretAccessKey string  
    SessionToken    string
}

type PutObjectInput struct {
    Bucket      *string   // Required
    Key         *string   // Required  
    Body        io.Reader // Required
    ContentType *string   // Optional
}

type UploadResult struct {
    Status     string   // "success" or "pending"
    TxHashes   []string // Blockchain transaction hashes
    Location   string   // Object URL
    ETag       string   // Entity tag
    UploadCost string   // Cost in wei
    // ... more fields
}
```

## License
