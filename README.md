# 0G Storage S3 SDK

Go helpers for the 0G S3-compatible storage gateway.

The gateway speaks S3 — for object operations (PUT / GET / HEAD / LIST / DELETE / multipart / presigned URLs) use the standard [`aws-sdk-go-v2/service/s3`](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/service/s3) directly. This SDK provides only the bits a stock S3 SDK can't do on its own:

- **`Signup`** — issue AKID / secret access keys for a wallet via the gateway's EIP-712 RegisterStream flow.
- **`Deposit`** — fund a user's buffer balance by calling `S3StorageServing.depositForUser` on chain.
- **`NewS3Client`** — convenience factory returning a properly-configured `*s3.Client` (custom endpoint, path-style, SigV4) wired with credentials from `Signup`.

## Install

```bash
go get github.com/0gfoundation/0g-storage-s3-sdk
```

Requires Go 1.23+.

## Quick start

```go
import (
    "context"
    "math/big"

    "github.com/aws/aws-sdk-go-v2/service/s3"
    "github.com/ethereum/go-ethereum/common"
    "github.com/ethereum/go-ethereum/crypto"

    "github.com/0gfoundation/0g-storage-s3-sdk/client"
)

priv, _ := crypto.HexToECDSA("your-wallet-hex-no-0x")

// 1. Signup: returns AKID + secret + the gateway's S3 endpoint URL.
signup, err := client.Signup(ctx, client.SignupParams{
    GatewayURL: "https://gateway.0g.ai",
    Wallet:     priv,
    StreamID:   common.HexToHash("0x..."),
    ChainID:    big.NewInt(16601),
})

// 2. Deposit native token into the user's buffer.
_, err = client.Deposit(ctx, client.DepositParams{
    RPCURL:                  "https://evmrpc-testnet.0g.ai",
    S3StorageServingAddress: common.HexToAddress("0x..."),
    SponsorKey:              priv, // same wallet, or a separate sponsor
    User:                    crypto.PubkeyToAddress(priv.PublicKey),
    AmountWei:               big.NewInt(1e15),
    WaitForReceipt:          true,
})

// 3. Build an S3 client and use it like any AWS S3 client.
s3c, err := client.NewS3Client(ctx, client.S3ClientParams{
    EndpointURL: signup.EndpointURL,
    Credentials: signup.Credentials,
})

_, err = s3c.PutObject(ctx, &s3.PutObjectInput{ /* ... */ })
```

See [`examples/end-to-end/main.go`](examples/end-to-end/main.go) for a runnable script that exercises the full flow against a live gateway. Configure via `.env.example`.

## Prerequisites for signup

The gateway requires that the user's wallet has GRANTed writer authority to the gateway's *server data wallet* on the target stream **before** Signup can succeed. Without the GRANT, Signup returns `client.ErrGrantNotYetObserved` after retrying.

The GRANT is a one-time per-user, per-stream operation. Run it via:

- The `0g-cli` storage tool, or
- The [`0g-storage-client` Go SDK](https://github.com/0gfoundation/0g-storage-client)'s `kv.NewBatcher` with `GrantWriteRole`.

The gateway operator publishes the server data wallet address; pass it as the GRANT target.

(A future SDK release may bundle the GRANT step into `Signup` — tracked in the issues.)

## What's *not* in this SDK

- **S3 object verbs.** Use `aws-sdk-go-v2/service/s3` — it already speaks the gateway's SigV4 + presigned URL surface natively.
- **Multipart upload.** Use `manager.NewUploader` from the AWS SDK — works against the gateway with no wrapper needed.
- **Presigned URLs.** Use `s3.NewPresignClient`. The gateway's e2e suite exercises this directly: see [tests/presigned.py](https://github.com/0gfoundation/0g-storage-s3-server/blob/main/test/e2e/tests/presigned.py).

These all "just work" against the gateway because being S3-compatible was the whole point.

## Testing

Unit tests (no network):

```bash
go test ./...
```

The signup `Roundtrip` test pins the EIP-712 typed-data construction — if the domain name, field order, or message keys ever drift from what the gateway expects, recovery fails and the test catches it.

## License

MIT.
