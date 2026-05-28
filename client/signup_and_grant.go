package client

import (
	"context"
	"errors"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
)

// SignupAndGrantParams composes a Signup call with an automatic
// first-time Grant when the gateway returns 425.
type SignupAndGrantParams struct {
	// Signup is the underlying gateway signup call. Required.
	Signup SignupParams

	// RPCURL is the EVM RPC endpoint used to publish the
	// GrantWriteRole tx on first signup. Must be set.
	RPCURL string

	// IndexerURL is the storage indexer used to pick nodes for the
	// GRANT blob upload. Must be set.
	IndexerURL string

	// ExpectedReplica forwards to Grant. Zero defaults to 1.
	ExpectedReplica uint
}

// SignupAndGrant runs the full first-time-credentials flow:
//
//  1. Call Signup. If the gateway returns credentials immediately, done.
//  2. On 425 (grant not yet observed), use the server-supplied
//     `server_data_wallet` to publish a GrantWriteRole tx authorising
//     that wallet to write to the user's stream.
//  3. Call Signup again. The KV node should now observe the grant and
//     the gateway mints credentials.
//
// Suitable for one-shot CLIs / SDK examples where the user is willing
// to spend a tx for credentials. For finer control (e.g. confirming
// the user before paying gas), call Signup + Grant + Signup directly.
func SignupAndGrant(ctx context.Context, p SignupAndGrantParams) (*SignupResult, error) {
	if p.RPCURL == "" {
		return nil, errors.New("signup-and-grant: RPCURL required")
	}
	if p.IndexerURL == "" {
		return nil, errors.New("signup-and-grant: IndexerURL required")
	}

	res, err := Signup(ctx, p.Signup)
	if err == nil {
		return res, nil
	}

	var te *GrantNotYetObservedError
	if !errors.As(err, &te) {
		return nil, err
	}
	if te.ServerDataWalletAddress == (common.Address{}) {
		return nil, fmt.Errorf("signup-and-grant: gateway returned 425 without server_data_wallet; cannot grant: %w", err)
	}

	streamID := te.StreamID
	if streamID == (common.Hash{}) {
		streamID = p.Signup.StreamID
	}

	if _, err := Grant(ctx, GrantParams{
		RPCURL:          p.RPCURL,
		IndexerURL:      p.IndexerURL,
		Wallet:          p.Signup.Wallet,
		StreamID:        streamID,
		Grantee:         te.ServerDataWalletAddress,
		ExpectedReplica: p.ExpectedReplica,
	}); err != nil {
		return nil, fmt.Errorf("grant after 425: %w", err)
	}

	return Signup(ctx, p.Signup)
}
