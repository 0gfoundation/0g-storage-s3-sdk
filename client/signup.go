package client

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

// ErrGrantNotYetObserved is returned by Signup when, after MaxRetries
// attempts, the gateway still reports 425 Too Early — i.e. the KV node
// hasn't observed the user's GRANT_WRITER_ROLE Flow tx granting writer
// authority to the gateway's server data wallet.
//
// On 425 the gateway also surfaces the stream's owning server and that
// server's data wallet; callers should use `errors.As` against
// `*GrantNotYetObservedError` to recover those values, submit a
// GRANT_WRITER_ROLE tx (see Grant), and call Signup again.
var ErrGrantNotYetObserved = errors.New("grant_not_yet_observed: the gateway has not observed the GRANT_WRITER_ROLE tx; submit one for the stream then retry")

// GrantNotYetObservedError carries the gateway-supplied context that
// the caller needs to perform the GRANT_WRITER_ROLE step:
//
//   - StreamID: the sticky stream id resolved by the gateway (may
//     differ from what the caller submitted if the account was
//     previously assigned a different streamId).
//   - ServerDataWalletAddress: the EOA the caller must grant writer
//     authority to. This is the gateway's data wallet, not the
//     router's provider wallet.
//
// Errors.Is matches ErrGrantNotYetObserved so existing callers that
// only sentinel-check keep working.
type GrantNotYetObservedError struct {
	StreamID                common.Hash
	ServerDataWalletAddress common.Address
}

func (e *GrantNotYetObservedError) Error() string {
	return fmt.Sprintf("%s (stream=%s server_data_wallet=%s)",
		ErrGrantNotYetObserved, e.StreamID.Hex(), e.ServerDataWalletAddress.Hex())
}

func (e *GrantNotYetObservedError) Unwrap() error { return ErrGrantNotYetObserved }

// SignupParams configures a Signup call.
type SignupParams struct {
	// GatewayURL is the gateway's HTTP endpoint, e.g.
	// "https://gateway.0g.ai". No trailing slash required.
	GatewayURL string

	// Wallet signs the RegisterStream EIP-712 message that proves
	// stream ownership to the KV node.
	Wallet *ecdsa.PrivateKey

	// StreamID is the user's per-wallet KV stream identifier.
	// Production callers derive it via the StreamIdDerivation
	// EIP-712 flow (see ARCHITECTURE.md §4); tests typically use a
	// deterministic test value. This SDK accepts whatever the caller
	// provides — the KV node verifies the matching signature.
	StreamID common.Hash

	// ChainID is the EVM chain id used in the EIP-712 domain. Must
	// match the chain the KV node and gateway are deployed on.
	ChainID *big.Int

	// RetryInterval is how long to wait between attempts when the
	// gateway returns 425 Too Early. The gateway's Retry-After
	// header takes precedence if set. Default: 3s.
	RetryInterval time.Duration

	// MaxRetries is how many times Signup will retry on 425 before
	// returning ErrGrantNotYetObserved. Default: 5. Set to 0 to
	// fail fast on the first 425.
	MaxRetries int

	// HTTPClient is optional; if nil, http.DefaultClient is used.
	HTTPClient *http.Client
}

// Signup performs the gateway's unified signup flow:
//
//  1. Build an EIP-712 RegisterStream signature with the caller's wallet.
//  2. POST /api/auth/signup with (eoa, stream_id, register_stream_sig).
//  3. On 200: parse and return SignupResult (AKID + secret).
//  4. On 425: sleep Retry-After seconds, then retry. Returns
//     ErrGrantNotYetObserved if all MaxRetries attempts return 425.
//  5. Any other status: return the response body as an error.
//
// Idempotent: calling Signup multiple times with the same wallet/streamId
// after a successful 200 mints fresh AKID/secret each time. The old
// credentials remain valid until revoked.
func Signup(ctx context.Context, p SignupParams) (*SignupResult, error) {
	if err := validateSignupParams(p); err != nil {
		return nil, err
	}
	if p.RetryInterval == 0 {
		p.RetryInterval = 3 * time.Second
	}
	if p.MaxRetries == 0 {
		p.MaxRetries = 5
	}
	httpClient := p.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	walletAddr := crypto.PubkeyToAddress(p.Wallet.PublicKey)
	sig, err := SignRegisterStream(p.Wallet, p.ChainID, walletAddr, p.StreamID)
	if err != nil {
		return nil, fmt.Errorf("sign register-stream: %w", err)
	}

	body, _ := json.Marshal(map[string]string{
		"eoa":                  walletAddr.Hex(),
		"stream_id":            p.StreamID.Hex(),
		"register_stream_sig":  sig,
	})

	url := p.GatewayURL + "/api/auth/signup"

	var lastTooEarly *GrantNotYetObservedError
	for attempt := 0; attempt <= p.MaxRetries; attempt++ {
		att, err := doSignup(ctx, httpClient, url, body)
		if err != nil {
			return nil, err
		}
		if att.result != nil {
			return att.result, nil
		}
		lastTooEarly = att.tooEarly
		if attempt == p.MaxRetries {
			break
		}
		wait := att.retryAfter
		if wait <= 0 {
			wait = p.RetryInterval
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
	}
	if lastTooEarly != nil {
		return nil, lastTooEarly
	}
	return nil, ErrGrantNotYetObserved
}

func validateSignupParams(p SignupParams) error {
	if p.GatewayURL == "" {
		return errors.New("signup: GatewayURL required")
	}
	if p.Wallet == nil {
		return errors.New("signup: Wallet required")
	}
	if p.ChainID == nil || p.ChainID.Sign() <= 0 {
		return errors.New("signup: positive ChainID required")
	}
	if p.StreamID == (common.Hash{}) {
		return errors.New("signup: StreamID required (zero hash not accepted)")
	}
	return nil
}

// signupAttempt captures the outcome of one POST attempt. Exactly one
// of `result` (200) or `tooEarly` (425) is populated; non-recoverable
// failures bypass this struct and return as a plain error.
type signupAttempt struct {
	result     *SignupResult
	tooEarly   *GrantNotYetObservedError
	retryAfter time.Duration
}

func doSignup(ctx context.Context, hc *http.Client, url string, body []byte) (*signupAttempt, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("post signup: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	switch resp.StatusCode {
	case http.StatusOK:
		var raw struct {
			StreamID                string `json:"stream_id"`
			ServerID                uint   `json:"server_id"`
			EndpointURL             string `json:"endpoint_url"`
			ServerDataWalletAddress string `json:"server_data_wallet"`
			AccessKeyID             string `json:"access_key_id"`
			SecretAccessKey         string `json:"secret_access_key"`
		}
		if err := json.Unmarshal(respBody, &raw); err != nil {
			return nil, fmt.Errorf("parse signup response: %w", err)
		}
		return &signupAttempt{
			result: &SignupResult{
				StreamID:                common.HexToHash(raw.StreamID),
				ServerID:                raw.ServerID,
				EndpointURL:             raw.EndpointURL,
				ServerDataWalletAddress: common.HexToAddress(raw.ServerDataWalletAddress),
				Credentials: Credentials{
					AccessKeyID:     raw.AccessKeyID,
					SecretAccessKey: raw.SecretAccessKey,
				},
			},
		}, nil
	case http.StatusTooEarly:
		// 425 — gateway hasn't seen the GRANT. Parse the JSON body
		// for stream_id + server_data_wallet so the caller can do a
		// first-time grant; fall back to a zero-value tooEarly if
		// the body is missing/legacy (older gateway version).
		retryAfter := time.Duration(0)
		if h := resp.Header.Get("Retry-After"); h != "" {
			if secs, err := strconv.Atoi(h); err == nil && secs > 0 {
				retryAfter = time.Duration(secs) * time.Second
			}
		}
		var raw struct {
			Error            string `json:"error"`
			StreamID         string `json:"stream_id"`
			ServerDataWallet string `json:"server_data_wallet"`
		}
		_ = json.Unmarshal(respBody, &raw)
		te := &GrantNotYetObservedError{}
		if raw.StreamID != "" {
			te.StreamID = common.HexToHash(raw.StreamID)
		}
		if raw.ServerDataWallet != "" {
			te.ServerDataWalletAddress = common.HexToAddress(raw.ServerDataWallet)
		}
		return &signupAttempt{tooEarly: te, retryAfter: retryAfter}, nil
	default:
		return nil, fmt.Errorf("signup failed: %d %s", resp.StatusCode, string(respBody))
	}
}

// SignRegisterStream produces the 0x-prefixed hex signature the
// gateway expects in the `register_stream_sig` field of POST
// /api/auth/signup. Exposed separately so callers can sign offline
// (HSM, hardware wallet) and pass the signature into a Signup call
// that takes pre-signed input — though for typical use, Signup
// signs internally.
//
// EIP-712 typed data:
//
//	domain  = ("0G Storage Scan", "1", chainId)
//	type    = RegisterStream(string purpose, address wallet, bytes32 streamId)
//	message = ("register-stream", wallet, streamId)
//
// Domain matches 0G Storage Scan so a wallet has one streamId
// identity across the 0G ecosystem.
func SignRegisterStream(privKey *ecdsa.PrivateKey, chainID *big.Int, wallet common.Address, streamID common.Hash) (string, error) {
	td := apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": []apitypes.Type{
				{Name: "name", Type: "string"},
				{Name: "version", Type: "string"},
				{Name: "chainId", Type: "uint256"},
			},
			"RegisterStream": []apitypes.Type{
				{Name: "purpose", Type: "string"},
				{Name: "wallet", Type: "address"},
				{Name: "streamId", Type: "bytes32"},
			},
		},
		PrimaryType: "RegisterStream",
		Domain: apitypes.TypedDataDomain{
			Name:    "0G Storage Scan",
			Version: "1",
			ChainId: math.NewHexOrDecimal256(chainID.Int64()),
		},
		Message: apitypes.TypedDataMessage{
			"purpose":  "register-stream",
			"wallet":   wallet.Hex(),
			"streamId": streamID[:],
		},
	}
	domainSep, err := td.HashStruct("EIP712Domain", td.Domain.Map())
	if err != nil {
		return "", fmt.Errorf("hash domain: %w", err)
	}
	typedHash, err := td.HashStruct(td.PrimaryType, td.Message)
	if err != nil {
		return "", fmt.Errorf("hash message: %w", err)
	}
	digest := crypto.Keccak256(append(append([]byte{0x19, 0x01}, domainSep...), typedHash...))
	sig, err := crypto.Sign(digest, privKey)
	if err != nil {
		return "", fmt.Errorf("sign: %w", err)
	}
	// crypto.Sign returns v as 0/1; Ethereum signatures use 27/28.
	sig[64] += 27
	return "0x" + hex.EncodeToString(sig), nil
}
