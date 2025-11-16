# 0g Storage S3 SDK for Go

A comprehensive Go SDK for interacting with 0g Storage using S3-compatible API. Features AWS SDK-style interface with full support for authentication, file uploads, and 0g-storage specific parameters.

## Features

- **🔐 Authentication**: Full EIP-4361 SIWE compliance using [`github.com/spruceid/siwe-go`](https://github.com/spruceid/siwe-go)
- **📤 File Upload**: AWS SDK-style upload client with progress monitoring
- **⚡ 0g-Storage Integration**: Complete support for 0g-storage specific parameters
- **💰 Smart Fee Management**: Automatic gas fee estimation with manual override option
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

    fmt.Printf("Upload completed!\n")
    fmt.Printf("Transaction Hashes: %v\n", result.TxHashes)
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
    Fee:              0,                             // Upload fee (0 = auto-estimate)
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
    Fee:              0,      // 0 = automatic fee estimation (recommended)
    FinalityRequired: true,   // Wait for transaction finality
    ExpectedReplica:  3,      // Higher replication for production
}

// Or specify minimum fee manually
config := &client.UploadConfig{
    SkipTx:           false,  // Submit to blockchain (costs money)
    Fee:              0.1,    // Minimum fee in ETH (must be >= estimated fee)
    FinalityRequired: true,   // Wait for transaction finality
    ExpectedReplica:  3,      // Higher replication for production
}
```

**Fee Behavior:**
- `Fee: 0` → Server automatically estimates optimal fee based on upload size and network conditions
- `Fee: > 0` → Server validates provided fee meets estimated minimum, uses provided amount
- Insufficient balance or fee below estimate → Upload rejected with error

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
    fmt.Printf("Transaction Hashes: %v\n", result.TxHashes)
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
    TxHashes   []string // Blockchain transaction hashes (one per root)
    Key        string   // Object key
    Bucket     string   // Bucket name
    DataSize   int64    // Size of uploaded data
    UploadCost string   // Cost in wei (as string)
    Roots      []string // Merkle roots of uploaded fragments (one per txHash)
    ETag       string   // ETag header (comma-joined roots)
}
```

### Fee Estimation & Cost Management

The SDK provides automatic fee estimation for optimal cost management:

**Automatic Fee Estimation (Recommended)**
```go
config := &client.UploadConfig{
    SkipTx: false,  // Enable blockchain transaction
    Fee:    0,      // 0 = automatic estimation
}
// Server estimates optimal fee based on file size and network conditions
```

**Manual Fee Specification**
```go
config := &client.UploadConfig{
    SkipTx: false,  // Enable blockchain transaction
    Fee:    0.05,   // Minimum fee in ETH (must meet estimated requirement)
}
// Server validates fee meets minimum, uses provided amount
```

**Fee Validation Process:**
1. Server estimates optimal fee using 0g-storage client
2. If `Fee: 0` → Uses estimated fee automatically
3. If `Fee: > 0` → Validates fee ≥ estimated fee
4. Account balance checked before upload
5. Fee deducted from account on successful upload

**Cost Optimization Tips:**
- Use `Fee: 0` for automatic optimization
- Set `ExpectedReplica: 1` for development/testing
- Set `ExpectedReplica: 3+` for production data safety
- Use `SkipTx: true` for free development uploads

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

## Header Mapping

The SDK automatically maps upload configuration to HTTP headers:

| Config Field | HTTP Header | Description |
|-------------|-------------|-------------|
| Tags | X-0g-Tags | Transaction tags |
| ExpectedReplica | X-0g-Expected-Replica | Number of replicas |
| SkipTx | X-0g-Skip-Tx | Skip blockchain transaction |
| Fee | X-0g-Fee | Upload fee (0 = auto-estimate, >0 = minimum fee) |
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