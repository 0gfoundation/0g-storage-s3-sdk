# 0g Storage S3 SDK for Go

A comprehensive Go SDK for interacting with 0g Storage using S3-compatible API. Features AWS SDK-style interface with full support for authentication, file uploads, and 0g-storage specific parameters.

## Features

- **🔐 Authentication**: Full EIP-4361 SIWE compliance using [`github.com/spruceid/siwe-go`](https://github.com/spruceid/siwe-go)
- **📤 File Upload**: AWS SDK-style upload client with progress monitoring
- **⚡ 0g-Storage Integration**: Complete support for 0g-storage specific parameters
- **💰 Fee Management**: Automatic gas fee estimation and validation
- **🔄 Dual Modes**: Both development (free) and production (paid) upload modes
- **📊 Progress Tracking**: Real-time upload progress events
- **🛡️ Production Ready**: Comprehensive error handling and validation

## Installation

```bash
go get github.com/0gfoundation/0g-storage-s3-sdk
```

## Quick Start - Authentication

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/0gfoundation/0g-storage-s3-sdk/client"
)

func main() {
    // Create a new client
    c := client.New("http://localhost:8080")
    
    // Get a nonce for signing
    nonce, err := c.Auth.GetNonce()
    if err != nil {
        log.Fatalf("Failed to get nonce: %v", err)
    }
    
    // Create a SIWE message using server defaults
    messageText := c.SIWEUtils.CreateAndFormatSIWEMessage(
        client.DefaultDomain,    // "0g-storage-s3-server"
        "0x...",                 // your Ethereum address
        "https://your-app.com",  // your app URI
        nonce.Nonce,
        client.DefaultChainID,   // 1 (Ethereum mainnet)
    )
    
    // Sign the message with your wallet, then verify
    signature := "0x..." // your wallet signature
    
    result, err := c.Auth.VerifySignature(messageText, signature)
    if err != nil {
        log.Fatalf("Failed to verify signature: %v", err)
    }
    
    fmt.Printf("Access Key ID: %s\n", result.AccessKeyID)
    fmt.Printf("Secret Access Key: %s\n", result.SecretAccessKey)
    fmt.Printf("Session Token: %s\n", result.SessionToken)
}
```

## Quick Start - File Upload

```go
package main

import (
    "fmt"
    "log"
    "strings"
    
    "github.com/0gfoundation/0g-storage-s3-sdk/client"
)

func main() {
    // Setup upload parameters
    params := client.UploadParams{
        Bucket: "my-bucket",
        Key:    "my-file.txt",
        Body:   strings.NewReader("Hello, 0g Storage!"),
    }

    // Create upload instance
    upload := client.NewUpload("https://your-0g-s3-server.com", params, nil)

    // Monitor progress
    upload.On("httpUploadProgress", func(progress interface{}) {
        p := progress.(client.UploadProgress)
        percentage := float64(p.Loaded) / float64(p.Total) * 100
        fmt.Printf("Progress: %.2f%%\n", percentage)
    })

    // Perform upload
    result, err := upload.Done()
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Upload completed! TxHash: %s\n", result.TxHash)
    fmt.Printf("Merkle Roots: %v\n", result.Roots)
    fmt.Printf("Upload Cost: %s wei\n", result.UploadCost)
}
```

# Authentication

## SIWE (Sign-In with Ethereum) Authentication

The SDK uses EIP-4361 compliant SIWE authentication for secure access to 0g Storage.

### Authentication Flow

1. **Get Nonce**: Request a unique nonce from the server
2. **Create Message**: Generate a SIWE message with the nonce
3. **Sign Message**: Sign with your Ethereum wallet
4. **Verify Signature**: Submit to server for verification
5. **Get Credentials**: Receive S3-compatible access credentials

### Complete Example

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/0gfoundation/0g-storage-s3-sdk/client"
)

func main() {
    c := client.New("http://localhost:8080")
    
    // Step 1: Get nonce
    nonceResp, err := c.Auth.GetNonce()
    if err != nil {
        log.Fatalf("Failed to get nonce: %v", err)
    }
    
    // Step 2: Create SIWE message
    address := "0x742d35Cc6639C0532fEb91b24EC3ca77C52C2fE0"
    uri := "https://my-dapp.com"
    
    message := c.SIWEUtils.CreateAndFormatSIWEMessage(
        "0g-storage-s3-server",  // domain
        address,                 // your address
        uri,                     // app URI
        nonceResp.Nonce,         // server nonce
        1,                       // chain ID
    )
    
    fmt.Printf("Message to sign:\n%s\n", message)
    
    // Step 3: Sign with your wallet (implementation depends on your wallet setup)
    // This is where you'd integrate with your wallet library
    signature := signWithWallet(message, privateKey) // your implementation
    
    // Step 4: Verify signature and get credentials
    result, err := c.Auth.VerifySignature(message, signature)
    if err != nil {
        log.Fatalf("Failed to verify: %v", err)
    }
    
    // Step 5: Use credentials for S3 operations
    fmt.Printf("✅ Authentication successful!\n")
    fmt.Printf("Access Key: %s\n", result.AccessKeyID)
    fmt.Printf("Secret Key: %s\n", result.SecretAccessKey)
    fmt.Printf("Session Token: %s\n", result.SessionToken)
    fmt.Printf("Access Bucket: %s\n", result.AccessBucket)
    fmt.Printf("Folder Path: %s\n", result.FolderPath)
}
```

# File Upload

## Upload Client - AWS SDK Style

The upload client provides a familiar AWS SDK interface while integrating 0g-storage specific features.

### Basic Upload

```go
// Setup upload parameters
params := client.UploadParams{
    Bucket: "my-bucket",
    Key:    "path/to/file.txt",
    Body:   strings.NewReader("File content"),
}

// Create and execute upload
upload := client.NewUpload("https://server.com", params, nil)
result, err := upload.Done()
```

### Configuration Options

#### UploadConfig - 0g-Storage Parameters

```go
config := &client.UploadConfig{
    Tags:             "0x",                          // Transaction tags
    ExpectedReplica:  1,                             // Number of replicas
    TaskSize:         10,                            // Task size
    FinalityRequired: false,                         // Wait for finality
    SkipTx:           true,                          // Skip blockchain tx (free mode)
    Fee:              0.001,                         // Upload fee (ETH/tokens)
    Nonce:            0,                             // Transaction nonce
    MaxGasPrice:      20000000000,                   // Max gas price (wei)
    NRetries:         3,                             // Retry attempts
    Step:             15,                            // Step parameter
    Method:           "min",                         // Selection method
    FullTrusted:      true,                          // Use trusted nodes
    FragmentSize:     4 * 1024 * 1024 * 1024,      // 4GB fragment size
    Routines:         8,                             // Parallel routines
    Timeout:          300,                           // Timeout (seconds)
    Indexer:          "https://indexer-storage-turbo.0g.ai", // Indexer URL
}
```

#### UploadOptions - Additional Settings

```go
options := &client.UploadOptions{
    Credentials:       credentials,                  // S3 credentials
    Config:           uploadConfig,                  // 0g-storage config
    QueueSize:        4,                             // Concurrency (future)
    PartSize:         1024 * 1024 * 5,             // Part size (future)
    LeavePartsOnError: false,                       // Cleanup on error (future)
}
```

### Upload Modes

#### Development Mode (Free Uploads)

```go
config := &client.UploadConfig{
    SkipTx: true,  // No blockchain transaction, no cost
    Fee:    0,     // Free uploads for testing
}
```

#### Production Mode (With Blockchain Cost)

```go
config := &client.UploadConfig{
    SkipTx:           false,  // Submit to blockchain (costs money)
    Fee:              0.1,    // Must be >= estimated fee
    FinalityRequired: true,   // Wait for transaction finality
    ExpectedReplica:  3,      // Higher replication for production
}
```

### Progress Monitoring

```go
upload.On("httpUploadProgress", func(progress interface{}) {
    p := progress.(client.UploadProgress)
    percentage := float64(p.Loaded) / float64(p.Total) * 100
    fmt.Printf("Upload progress: %.2f%% (%d/%d bytes)\n", 
        percentage, p.Loaded, p.Total)
})
```

### Complete Upload Example

```go
func uploadFile() {
    // Authentication credentials (from previous auth step)
    credentials := &client.Credentials{
        AccessKeyID:     "AKIA...",
        SecretAccessKey: "secret...",
        SessionToken:    "token...",
    }

    // Configure upload
    uploadConfig := &client.UploadConfig{
        Tags:             "0x",
        ExpectedReplica:  1,
        FinalityRequired: false,
        SkipTx:           true,  // Free mode for testing
        Fee:              0,
        Routines:         8,
        Indexer:          "https://indexer-storage-turbo.0g.ai",
    }

    // Setup upload
    params := client.UploadParams{
        Bucket: "my-bucket",
        Key:    "documents/report.pdf",
        Body:   fileReader, // your file data
    }

    options := &client.UploadOptions{
        Credentials: credentials,
        Config:      uploadConfig,
    }

    // Create upload
    upload := client.NewUpload("https://your-0g-s3-server.com", params, options)

    // Monitor progress
    upload.On("httpUploadProgress", func(progress interface{}) {
        p := progress.(client.UploadProgress)
        fmt.Printf("Uploading: %.1f%% complete\n", 
            float64(p.Loaded)/float64(p.Total)*100)
    })

    // Execute upload
    result, err := upload.Done()
    if err != nil {
        log.Fatalf("Upload failed: %v", err)
    }

    // Success!
    fmt.Printf("✅ Upload successful!\n")
    fmt.Printf("Status: %s\n", result.Status)
    fmt.Printf("Transaction Hash: %s\n", result.TxHash)
    fmt.Printf("Data Size: %d bytes\n", result.DataSize)
    fmt.Printf("Upload Cost: %s wei\n", result.UploadCost)
    fmt.Printf("Merkle Roots: %v\n", result.Roots)
    fmt.Printf("ETag: %s\n", result.ETag)
}
```

### Upload Results

```go
type UploadResult struct {
    Status     string   // "success" or "pending"
    TxHash     string   // Blockchain transaction hash
    TxSeq      uint64   // Transaction sequence number
    Key        string   // Object key
    Bucket     string   // Bucket name
    DataSize   int64    // Size of uploaded data
    UploadCost string   // Cost in wei (as string)
    Roots      []string // Merkle roots of uploaded fragments
    ETag       string   // ETag header (comma-joined roots)
}
```

## API Reference

### Auth Client

#### `GetNonce() (*GetNonceResponse, error)`
Requests a unique nonce from the server for SIWE authentication.

#### `VerifySignature(message, signature string) (*VerifySignResult, error)`
Verifies a SIWE signature and returns S3 credentials.

### SIWE Utils

#### `CreateAndFormatSIWEMessage(domain, address, uri, nonce string, chainID int) string`
Creates a properly formatted SIWE message for signing.

### Upload Client

#### `NewUpload(baseURL string, params UploadParams, options *UploadOptions) *Upload`
Creates a new upload instance.

#### `upload.On(event string, handler func(interface{}))`
Adds event listeners for upload progress.

#### `upload.Done() (*UploadResult, error)`
Executes the upload and returns the result.

#### `upload.Abort() error`
Cancels an ongoing upload.

## Data Types

### Authentication Types

```go
type Credentials struct {
    AccessKeyID     string `json:"accessKeyId"`
    SecretAccessKey string `json:"secretAccessKey"`
    SessionToken    string `json:"sessionToken"`
}

type VerifySignResult struct {
    Credentials
    Expiration   int64  `json:"expiration"`
    AccessBucket string `json:"accessBucket"`
    FolderPath   string `json:"folderPath"`
    Token        string `json:"token"`
}

type GetNonceResponse struct {
    Nonce string `json:"nonce"`
}
```

### Upload Types

```go
type UploadParams struct {
    Bucket string    // S3 bucket name
    Key    string    // S3 object key  
    Body   io.Reader // Data to upload
}

type UploadProgress struct {
    Loaded int64 // Bytes uploaded so far
    Total  int64 // Total bytes to upload
    Part   int   // Current part number
}
```

## Error Handling

All SDK methods return errors that should be properly handled:

```go
result, err := c.Auth.VerifySignature(message, signature)
if err != nil {
    // Handle the error appropriately
    log.Printf("Authentication failed: %v", err)
    return
}

upload := client.NewUpload(baseURL, params, options)
result, err := upload.Done()
if err != nil {
    // Handle upload errors
    fmt.Printf("Upload failed: %v\n", err)
    return
}
```

Common error scenarios:
- **Authentication**: Invalid signatures, expired nonces
- **Upload**: Network issues, insufficient balance, invalid configuration
- **Server**: HTTP 4xx/5xx status codes, service unavailable

## Header Mapping

The SDK automatically maps upload configuration to HTTP headers:

| Config Field | HTTP Header | Description |
|-------------|-------------|-------------|
| Tags | X-0g-Tags | Transaction tags |
| ExpectedReplica | X-0g-Expected-Replica | Number of replicas |
| SkipTx | X-0g-Skip-Tx | Skip blockchain transaction |
| Fee | X-0g-Fee | Upload fee amount |
| Indexer | X-0g-Indexer | Indexer service URL |
| FinalityRequired | X-0g-Finality-Required | Wait for finality |
| FragmentSize | X-0g-Fragment-Size | Fragment size in bytes |
| Routines | X-0g-Routines | Number of parallel routines |

## Examples

See the `examples/` directory for complete working examples:
- `examples/auth/main.go` - Authentication flow
- `examples/upload/main.go` - File upload examples

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the same license as the 0G Storage project.