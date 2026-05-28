package client

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math"
	"strings"

	zg_common "github.com/0gfoundation/0g-storage-client/common"
	"github.com/0gfoundation/0g-storage-client/common/blockchain"
	"github.com/0gfoundation/0g-storage-client/indexer"
	"github.com/0gfoundation/0g-storage-client/kv"
	"github.com/0gfoundation/0g-storage-client/transfer"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/sirupsen/logrus"
)

// GrantParams configures a Grant call.
type GrantParams struct {
	// RPCURL is the EVM RPC endpoint the Flow contract lives on.
	RPCURL string

	// IndexerURL is the storage indexer used to pick storage nodes
	// for the GRANT blob upload.
	IndexerURL string

	// Wallet is the stream owner's private key. It signs the Flow
	// submit tx that publishes the GrantWriteRole access-control op.
	Wallet *ecdsa.PrivateKey

	// StreamID is the stream whose write role is being granted.
	StreamID common.Hash

	// Grantee is the address being granted writer authority on the
	// stream. For the S3 gateway flow this is the server data wallet
	// returned in the signup 425 response (`server_data_wallet`).
	Grantee common.Address

	// ExpectedReplica is how many storage nodes must accept the
	// upload. Zero defaults to 1.
	ExpectedReplica uint
}

// Grant publishes a GrantWriteRole access-control op on the user's
// stream, authorising `Grantee` to write to it.
//
// Mechanics: the SDK packs a one-op KV stream-data blob
// (GrantWriteRole(streamId, grantee)) and submits it via the Flow
// contract — the same on-chain plumbing as a normal KV write. The KV
// node sees the AccessControl op in the published blob and updates
// its holding set; the gateway's signup endpoint can then observe the
// grant and mint credentials.
//
// Costs gas; idempotent at the protocol level — re-granting the same
// (stream, grantee) is harmless but wastes a tx.
//
// Returns the Flow.submit tx hash.
func Grant(ctx context.Context, p GrantParams) (common.Hash, error) {
	if err := validateGrantParams(p); err != nil {
		return common.Hash{}, err
	}

	// blockchain.NewWeb3 expects a hex-encoded key (no 0x prefix
	// required by the underlying signer manager, but stripping is
	// safe). crypto.Sign uses RFC 6979; the signer is plumbed into
	// the web3 client so Flow.submit signs with this key.
	keyHex := strings.TrimPrefix(common.Bytes2Hex(crypto.FromECDSA(p.Wallet)), "0x")
	w3, err := blockchain.NewWeb3(p.RPCURL, keyHex)
	if err != nil {
		return common.Hash{}, fmt.Errorf("connect rpc %s: %w", p.RPCURL, err)
	}
	defer w3.Close()

	idx, err := indexer.NewClient(p.IndexerURL, indexer.IndexerClientOption{
		LogOption: zg_common.LogOption{Logger: logrus.StandardLogger()},
	})
	if err != nil {
		return common.Hash{}, fmt.Errorf("indexer client: %w", err)
	}

	replica := p.ExpectedReplica
	if replica == 0 {
		replica = 1
	}
	nodes, err := idx.SelectNodes(ctx, replica, nil, "random", false)
	if err != nil {
		return common.Hash{}, fmt.Errorf("select storage nodes: %w", err)
	}

	// The version is for ordering KV writes; access-control ops are
	// version-independent so we use MaxUint64 (the same value the
	// CLI's `kv-write` uses by default).
	batcher := kv.NewBatcher(math.MaxUint64, nodes, w3, zg_common.LogOption{Logger: logrus.StandardLogger()})
	batcher.GrantWriteRole(p.StreamID, p.Grantee)

	txHash, err := batcher.Exec(ctx, transfer.UploadOption{
		ExpectedReplica:  replica,
		Method:           "random",
		FinalityRequired: transfer.TransactionPacked,
	})
	if err != nil {
		return common.Hash{}, fmt.Errorf("submit grant: %w", err)
	}
	return txHash, nil
}

func validateGrantParams(p GrantParams) error {
	if p.RPCURL == "" {
		return errors.New("grant: RPCURL required")
	}
	if p.IndexerURL == "" {
		return errors.New("grant: IndexerURL required")
	}
	if p.Wallet == nil {
		return errors.New("grant: Wallet required")
	}
	if p.StreamID == (common.Hash{}) {
		return errors.New("grant: StreamID required")
	}
	if p.Grantee == (common.Address{}) {
		return errors.New("grant: Grantee required")
	}
	return nil
}
