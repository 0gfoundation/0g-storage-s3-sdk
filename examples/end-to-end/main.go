// Example: full end-to-end flow against a running gateway.
//
//   1. Signup with the user's wallet → AKID/secret.
//   2. Deposit native token into the user's buffer.
//   3. Build an *s3.Client and exercise create-bucket / PUT / GET /
//      DELETE / delete-bucket.
//
// Required env vars (see .env.example):
//
//	GATEWAY_URL                  e.g. https://gateway.0g.ai
//	RPC_URL                      e.g. https://evmrpc-testnet.0g.ai
//	S3_STORAGE_SERVING_ADDRESS   the deployed contract proxy
//	PRIVATE_KEY                  user wallet hex (without 0x)
//	STREAM_ID                    32-byte hex with 0x prefix
//	CHAIN_ID                     numeric chain id
//
// Prerequisites:
//
//   * Your wallet has GRANTed writer authority to the gateway's
//     server data wallet on STREAM_ID. Without this, Signup returns
//     ErrGrantNotYetObserved after MaxRetries.
//   * Your wallet has enough native token to fund the buffer.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/0gfoundation/0g-storage-s3-sdk/client"
)

func main() {
	gatewayURL := mustEnv("GATEWAY_URL")
	rpcURL := mustEnv("RPC_URL")
	contractAddr := common.HexToAddress(mustEnv("S3_STORAGE_SERVING_ADDRESS"))
	priv, err := crypto.HexToECDSA(strings.TrimPrefix(mustEnv("PRIVATE_KEY"), "0x"))
	if err != nil {
		log.Fatalf("parse PRIVATE_KEY: %v", err)
	}
	streamID := common.HexToHash(mustEnv("STREAM_ID"))
	chainID, ok := new(big.Int).SetString(mustEnv("CHAIN_ID"), 10)
	if !ok {
		log.Fatalf("invalid CHAIN_ID: %s", os.Getenv("CHAIN_ID"))
	}
	wallet := crypto.PubkeyToAddress(priv.PublicKey)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// ----- 1. Signup ---------------------------------------------
	fmt.Println("→ Signup")
	signup, err := client.Signup(ctx, client.SignupParams{
		GatewayURL: gatewayURL,
		Wallet:     priv,
		StreamID:   streamID,
		ChainID:    chainID,
	})
	if err != nil {
		if errors.Is(err, client.ErrGrantNotYetObserved) {
			log.Fatal("Signup: the gateway has not observed your GRANT_WRITER_ROLE tx yet. " +
				"Submit one for the stream then retry.")
		}
		log.Fatalf("Signup: %v", err)
	}
	fmt.Printf("  AKID:     %s\n", signup.AccessKeyID)
	fmt.Printf("  endpoint: %s\n", signup.EndpointURL)
	fmt.Printf("  granted:  %s (the wallet you GRANTed)\n", signup.ServerDataWalletAddress.Hex())

	// ----- 2. Deposit --------------------------------------------
	amountWei := big.NewInt(1e15) // 0.001 native — adjust to taste
	fmt.Printf("→ Deposit %s wei for %s\n", amountWei, wallet.Hex())
	txHash, err := client.Deposit(ctx, client.DepositParams{
		RPCURL:                  rpcURL,
		S3StorageServingAddress: contractAddr,
		SponsorKey:              priv,
		User:                    wallet,
		AmountWei:               amountWei,
		WaitForReceipt:          true,
	})
	if err != nil {
		log.Fatalf("Deposit: %v", err)
	}
	fmt.Printf("  tx:       %s\n", txHash.Hex())
	// The gateway's chain listener picks up the UserDeposited event
	// asynchronously. Give it a moment before the first PUT — the
	// buffer needs to be credited locally for preflight to pass.
	fmt.Println("  waiting for the gateway's chain listener to credit the buffer...")
	time.Sleep(10 * time.Second)

	// ----- 3. S3 operations --------------------------------------
	fmt.Println("→ Build S3 client")
	s3c, err := client.NewS3Client(ctx, client.S3ClientParams{
		EndpointURL: signup.EndpointURL,
		Credentials: signup.Credentials,
	})
	if err != nil {
		log.Fatalf("NewS3Client: %v", err)
	}

	bucket := fmt.Sprintf("sdk-example-%d", time.Now().Unix())
	key := "hello.txt"
	body := []byte("hello from the 0G SDK")

	fmt.Printf("→ CreateBucket %s\n", bucket)
	if _, err := s3c.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: &bucket}); err != nil {
		log.Fatalf("CreateBucket: %v", err)
	}

	fmt.Printf("→ PutObject %s/%s (%d bytes)\n", bucket, key, len(body))
	put, err := s3c.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      &bucket,
		Key:         &key,
		Body:        bytes.NewReader(body),
		ContentType: ptr("text/plain"),
	})
	if err != nil {
		log.Fatalf("PutObject: %v", err)
	}
	fmt.Printf("  ETag:     %s\n", aws(put.ETag))

	fmt.Printf("→ GetObject %s/%s\n", bucket, key)
	get, err := s3c.GetObject(ctx, &s3.GetObjectInput{Bucket: &bucket, Key: &key})
	if err != nil {
		log.Fatalf("GetObject: %v", err)
	}
	defer get.Body.Close()
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(get.Body)
	if !bytes.Equal(buf.Bytes(), body) {
		log.Fatalf("body mismatch: got %q, want %q", buf.String(), body)
	}
	fmt.Printf("  body OK:  %q\n", buf.String())

	fmt.Printf("→ DeleteObject %s/%s\n", bucket, key)
	if _, err := s3c.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &bucket, Key: &key}); err != nil {
		log.Fatalf("DeleteObject: %v", err)
	}

	fmt.Printf("→ DeleteBucket %s\n", bucket)
	if _, err := s3c.DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: &bucket}); err != nil {
		var nsk *types.NoSuchBucket
		if !errors.As(err, &nsk) {
			log.Fatalf("DeleteBucket: %v", err)
		}
	}

	fmt.Println("\nDone.")
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("%s is required", k)
	}
	return v
}

func ptr[T any](v T) *T { return &v }

func aws[T any](p *T) string {
	if p == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%v", *p)
}
