// Full-op smoke: drive the entire customer flow against a running
// gateway. Closes the SDK acceptance test described in #3.
//
//	1. Derive the user's streamId from their wallet (no network).
//	2. First signup. Expected path: gateway returns 425, SDK auto-
//	   submits a GrantWriteRole tx, then retries until the KV node
//	   observes the grant. Returns AKID1/secret1.
//	3. Second signup. Expected path: immediate 200 with a *new*
//	   AKID2/secret2 (AWS-IAM-style rotation; AKID1 stays valid).
//	4. Exercise the S3 surface end-to-end with AKID2: CreateBucket,
//	   PutObject, HeadObject, GetObject, ListObjects, ListBuckets,
//	   DeleteObject, DeleteBucket.
//	5. Multipart upload to confirm large-object path.
//
// Required env (see .env.example):
//
//	GATEWAY_URL                  http://<host>:<port>
//	RPC_URL                      EVM RPC; CHAIN_ID is read from this
//	INDEXER_URL                  storage indexer for Grant blob upload
//	S3_STORAGE_SERVING_ADDRESS   gateway payment proxy
//	PRIVATE_KEY                  user wallet hex (with or without 0x)
//
// The wallet needs (a) native 0G for the Grant gas and (b) either
// a non-zero S3StorageServing buffer balance OR Payment-Layer-Service
// enrolment so the router auto-topups before the first PUT.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/0gfoundation/0g-storage-s3-sdk/client"
)

func main() {
	gatewayURL := mustEnv("GATEWAY_URL")
	rpcURL := mustEnv("RPC_URL")
	indexerURL := mustEnv("INDEXER_URL")
	_ = common.HexToAddress(mustEnv("S3_STORAGE_SERVING_ADDRESS")) // checked, used if Deposit added later
	priv, err := crypto.HexToECDSA(strings.TrimPrefix(mustEnv("PRIVATE_KEY"), "0x"))
	if err != nil {
		log.Fatalf("parse PRIVATE_KEY: %v", err)
	}
	wallet := crypto.PubkeyToAddress(priv.PublicKey)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// ----- 0. Pull chainId from the RPC, derive streamId -----------------
	fmt.Printf("→ Connecting to %s\n", rpcURL)
	eth, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		log.Fatalf("dial rpc: %v", err)
	}
	defer eth.Close()
	chainID, err := eth.ChainID(ctx)
	if err != nil {
		log.Fatalf("get chain id: %v", err)
	}
	fmt.Printf("  wallet:   %s\n", wallet.Hex())
	fmt.Printf("  chainId:  %d\n", chainID)

	streamID, err := client.DeriveStreamID(priv, chainID)
	if err != nil {
		log.Fatalf("derive stream id: %v", err)
	}
	fmt.Printf("  streamId: %s\n", streamID.Hex())

	// ----- 1. First signup -----------------------------------------------
	// SignupAndGrant: on the FIRST attempt the gateway returns 425 (it
	// hasn't observed a GRANT_WRITER_ROLE for the server data wallet on
	// this stream); the SDK reads server_data_wallet out of that 425
	// body, submits the Grant via Flow.submit, then keeps retrying
	// Signup until the KV node observes the grant. Returns AKID/secret.
	fmt.Println("\n→ First signup (expect 425 → auto-Grant → retry)")
	t0 := time.Now()
	first, err := client.SignupAndGrant(ctx, client.SignupAndGrantParams{
		Signup: client.SignupParams{
			GatewayURL:    gatewayURL,
			Wallet:        priv,
			StreamID:      streamID,
			ChainID:       chainID,
			RetryInterval: 3 * time.Second,
			MaxRetries:    30, // grant-observation can take a chain-listener tick or two
		},
		RPCURL:     rpcURL,
		IndexerURL: indexerURL,
	})
	if err != nil {
		log.Fatalf("first signup: %v", err)
	}
	fmt.Printf("  took:     %s\n", time.Since(t0).Truncate(time.Millisecond))
	fmt.Printf("  AKID#1:   %s\n", first.AccessKeyID)
	fmt.Printf("  granted:  %s (server data wallet)\n", first.ServerDataWalletAddress.Hex())

	// ----- 2. Second signup ----------------------------------------------
	// Same wallet + streamId. The grant is already observed so the
	// gateway returns 200 immediately with a *fresh* AKID — AWS-IAM
	// "create access key" semantics; both keys are valid in parallel.
	fmt.Println("\n→ Second signup (expect immediate 200 with a different AKID)")
	t0 = time.Now()
	second, err := client.Signup(ctx, client.SignupParams{
		GatewayURL: gatewayURL,
		Wallet:     priv,
		StreamID:   streamID,
		ChainID:    chainID,
	})
	if err != nil {
		log.Fatalf("second signup: %v", err)
	}
	fmt.Printf("  took:     %s\n", time.Since(t0).Truncate(time.Millisecond))
	fmt.Printf("  AKID#2:   %s\n", second.AccessKeyID)
	if second.AccessKeyID == first.AccessKeyID {
		log.Fatalf("second signup returned the same AKID — expected rotation")
	}
	if second.StreamID != first.StreamID {
		log.Fatalf("stream id changed between signups: %s → %s", first.StreamID.Hex(), second.StreamID.Hex())
	}

	// ----- 3. S3 ops with AKID#2 -----------------------------------------
	// Use the freshly minted AKID for the rest of the smoke. (AKID#1
	// is still valid against the gateway; the rotation just adds a
	// new credential pair, it doesn't revoke prior ones.)
	fmt.Println("\n→ Build S3 client (using AKID#2)")
	s3c, err := client.NewS3Client(ctx, client.S3ClientParams{
		EndpointURL: gatewayURL,
		Credentials: second.Credentials,
	})
	if err != nil {
		log.Fatalf("new s3 client: %v", err)
	}

	bucket := fmt.Sprintf("smoke-%d", time.Now().Unix())
	smallKey := "hello.txt"
	smallBody := []byte("hello from the 0G SDK")

	fmt.Printf("\n→ CreateBucket %s\n", bucket)
	if _, err := s3c.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: ptr(bucket)}); err != nil {
		log.Fatalf("CreateBucket: %v", err)
	}

	fmt.Printf("→ PutObject %s/%s (%d bytes)\n", bucket, smallKey, len(smallBody))
	put, err := s3c.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      ptr(bucket),
		Key:         ptr(smallKey),
		Body:        bytes.NewReader(smallBody),
		ContentType: ptr("text/plain"),
	})
	if err != nil {
		log.Fatalf("PutObject: %v", err)
	}
	fmt.Printf("  ETag:     %s\n", strDeref(put.ETag))

	fmt.Printf("→ HeadObject %s/%s\n", bucket, smallKey)
	head, err := s3c.HeadObject(ctx, &s3.HeadObjectInput{Bucket: ptr(bucket), Key: ptr(smallKey)})
	if err != nil {
		log.Fatalf("HeadObject: %v", err)
	}
	fmt.Printf("  size:     %d\n", int64Deref(head.ContentLength))
	fmt.Printf("  type:     %s\n", strDeref(head.ContentType))

	fmt.Printf("→ GetObject %s/%s\n", bucket, smallKey)
	get, err := s3c.GetObject(ctx, &s3.GetObjectInput{Bucket: ptr(bucket), Key: ptr(smallKey)})
	if err != nil {
		log.Fatalf("GetObject: %v", err)
	}
	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(get.Body); err != nil {
		log.Fatalf("read body: %v", err)
	}
	_ = get.Body.Close()
	if !bytes.Equal(buf.Bytes(), smallBody) {
		log.Fatalf("body mismatch: got %q, want %q", buf.String(), smallBody)
	}
	fmt.Printf("  body OK:  %q\n", buf.String())

	fmt.Printf("→ ListObjectsV2 %s\n", bucket)
	list, err := s3c.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: ptr(bucket)})
	if err != nil {
		log.Fatalf("ListObjectsV2: %v", err)
	}
	fmt.Printf("  count:    %d\n", int32Deref(list.KeyCount))
	for _, obj := range list.Contents {
		fmt.Printf("    - %s (%d bytes)\n", strDeref(obj.Key), int64Deref(obj.Size))
	}

	fmt.Println("→ ListBuckets")
	buckets, err := s3c.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		log.Fatalf("ListBuckets: %v", err)
	}
	found := false
	for _, b := range buckets.Buckets {
		if strDeref(b.Name) == bucket {
			found = true
		}
	}
	if !found {
		log.Fatalf("ListBuckets did not include %s", bucket)
	}
	fmt.Printf("  total:    %d (including %s)\n", len(buckets.Buckets), bucket)

	// ----- 4. Multipart upload -------------------------------------------
	// 6 MiB body → 2 × 5 MiB parts (AWS minimum part size); exercises
	// CreateMultipartUpload / UploadPart / CompleteMultipartUpload.
	mpKey := "big.bin"
	const partSize = 5 * 1024 * 1024
	mpBody := make([]byte, partSize+1024*1024)
	if _, err := rand.Read(mpBody); err != nil {
		log.Fatalf("rand: %v", err)
	}
	fmt.Printf("\n→ Multipart upload %s/%s (%d bytes, 2 parts)\n", bucket, mpKey, len(mpBody))

	create, err := s3c.CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{
		Bucket: ptr(bucket),
		Key:    ptr(mpKey),
	})
	if err != nil {
		log.Fatalf("CreateMultipartUpload: %v", err)
	}
	uploadID := create.UploadId

	var completed []types.CompletedPart
	for i, offset := 0, 0; offset < len(mpBody); i++ {
		end := offset + partSize
		if end > len(mpBody) {
			end = len(mpBody)
		}
		partNum := int32(i + 1)
		fmt.Printf("  part %d: bytes %d-%d\n", partNum, offset, end-1)
		up, err := s3c.UploadPart(ctx, &s3.UploadPartInput{
			Bucket:     ptr(bucket),
			Key:        ptr(mpKey),
			UploadId:   uploadID,
			PartNumber: &partNum,
			Body:       bytes.NewReader(mpBody[offset:end]),
		})
		if err != nil {
			log.Fatalf("UploadPart %d: %v", partNum, err)
		}
		pn := partNum
		completed = append(completed, types.CompletedPart{ETag: up.ETag, PartNumber: &pn})
		offset = end
	}

	if _, err := s3c.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
		Bucket:          ptr(bucket),
		Key:             ptr(mpKey),
		UploadId:        uploadID,
		MultipartUpload: &types.CompletedMultipartUpload{Parts: completed},
	}); err != nil {
		log.Fatalf("CompleteMultipartUpload: %v", err)
	}

	getMp, err := s3c.GetObject(ctx, &s3.GetObjectInput{Bucket: ptr(bucket), Key: ptr(mpKey)})
	if err != nil {
		log.Fatalf("GetObject multipart: %v", err)
	}
	mpBuf := new(bytes.Buffer)
	if _, err := mpBuf.ReadFrom(getMp.Body); err != nil {
		log.Fatalf("read multipart body: %v", err)
	}
	_ = getMp.Body.Close()
	if !bytes.Equal(mpBuf.Bytes(), mpBody) {
		log.Fatalf("multipart body mismatch: got %d bytes, want %d bytes", mpBuf.Len(), len(mpBody))
	}
	fmt.Printf("  body OK:  %d bytes round-tripped\n", mpBuf.Len())

	// ----- 5. Cleanup ----------------------------------------------------
	fmt.Println("\n→ Cleanup")
	for _, k := range []string{smallKey, mpKey} {
		if _, err := s3c.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: ptr(bucket), Key: ptr(k)}); err != nil {
			log.Fatalf("DeleteObject %s: %v", k, err)
		}
		fmt.Printf("  deleted:  %s\n", k)
	}
	if _, err := s3c.DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: ptr(bucket)}); err != nil {
		var nsk *types.NoSuchBucket
		if !errors.As(err, &nsk) {
			log.Fatalf("DeleteBucket: %v", err)
		}
	}
	fmt.Printf("  deleted:  %s\n", bucket)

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

func strDeref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func int64Deref(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

func int32Deref(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}
