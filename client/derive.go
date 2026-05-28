package client

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

// DeriveStreamID returns the wallet's canonical KV stream identifier.
//
// The streamId is `keccak256(SIG)` where `SIG` is an EIP-712 signature
// over a fixed message:
//
//	domain  = ("0G Storage Scan", "1", chainId)
//	type    = StreamIdDerivation(string purpose, address wallet)
//	message = ("streamId-derivation", wallet)
//
// Because Ethereum signatures use RFC 6979 (deterministic ECDSA), the
// same wallet signing the same canonical message always produces the
// exact same signature — and hence the same streamId — on any device.
// The user can re-derive their streamId from just their wallet, with
// no network access.
//
// We use the same EIP-712 domain as 0G Storage Scan, so a wallet has
// **one streamId across all 0G services** — writes via this gateway
// show up in the storage-scan UI and vice versa.
//
// See docs/SYSTEM_DESIGN.md §4 of 0g-storage-s3-server.
func DeriveStreamID(privKey *ecdsa.PrivateKey, chainID *big.Int) (common.Hash, error) {
	wallet := crypto.PubkeyToAddress(privKey.PublicKey)

	td := apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": []apitypes.Type{
				{Name: "name", Type: "string"},
				{Name: "version", Type: "string"},
				{Name: "chainId", Type: "uint256"},
			},
			"StreamIdDerivation": []apitypes.Type{
				{Name: "purpose", Type: "string"},
				{Name: "wallet", Type: "address"},
			},
		},
		PrimaryType: "StreamIdDerivation",
		Domain: apitypes.TypedDataDomain{
			Name:    "0G Storage Scan",
			Version: "1",
			ChainId: math.NewHexOrDecimal256(chainID.Int64()),
		},
		Message: apitypes.TypedDataMessage{
			"purpose": "streamId-derivation",
			"wallet":  wallet.Hex(),
		},
	}

	domainSep, err := td.HashStruct("EIP712Domain", td.Domain.Map())
	if err != nil {
		return common.Hash{}, fmt.Errorf("hash domain: %w", err)
	}
	typedHash, err := td.HashStruct(td.PrimaryType, td.Message)
	if err != nil {
		return common.Hash{}, fmt.Errorf("hash message: %w", err)
	}
	digest := crypto.Keccak256(append(append([]byte{0x19, 0x01}, domainSep...), typedHash...))

	sig, err := crypto.Sign(digest, privKey)
	if err != nil {
		return common.Hash{}, fmt.Errorf("sign: %w", err)
	}
	// crypto.Sign returns v as 0/1; Ethereum signatures use 27/28.
	// We apply the same fixup as SignRegisterStream so DeriveStreamID
	// and RegisterStream produce signatures consistent with the
	// rest of the 0G ecosystem.
	sig[64] += 27

	return common.BytesToHash(crypto.Keccak256(sig)), nil
}
