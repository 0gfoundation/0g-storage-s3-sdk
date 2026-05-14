package client

import (
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

// TestUnit_SignRegisterStream_Roundtrip pins the EIP-712 typed-data
// shape by signing with a known key, then recovering the signer and
// checking it matches the wallet address. If the typed-data
// construction drifts (wrong domain name, wrong field order, etc.),
// the recovery either fails or returns the wrong address.
func TestUnit_SignRegisterStream_Roundtrip(t *testing.T) {
	priv, err := crypto.HexToECDSA("4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318")
	if err != nil {
		t.Fatalf("parse test key: %v", err)
	}
	wallet := crypto.PubkeyToAddress(priv.PublicKey)
	chainID := big.NewInt(16601)
	streamID := common.HexToHash("0x0000000000000000000000000000000000000000000000000000000000000001")

	sigHex, err := SignRegisterStream(priv, chainID, wallet, streamID)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if !strings.HasPrefix(sigHex, "0x") || len(sigHex) != 2+130 {
		t.Fatalf("malformed signature: %s (want 0x + 130 hex chars)", sigHex)
	}

	sig := common.FromHex(sigHex)
	// Reverse the v adjustment SignRegisterStream applied
	// (Ethereum-form 27/28 → secp256k1 0/1) so crypto.SigToPub can
	// recover.
	if sig[64] >= 27 {
		sig[64] -= 27
	}

	// Reconstruct the same digest the signer produced.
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
			Name: "0G Storage Scan", Version: "1",
			ChainId: math.NewHexOrDecimal256(16601),
		},
		Message: apitypes.TypedDataMessage{
			"purpose":  "register-stream",
			"wallet":   wallet.Hex(),
			"streamId": streamID[:],
		},
	}
	domainSep, _ := td.HashStruct("EIP712Domain", td.Domain.Map())
	typedHash, _ := td.HashStruct(td.PrimaryType, td.Message)
	digest := crypto.Keccak256(append(append([]byte{0x19, 0x01}, domainSep...), typedHash...))

	pub, err := crypto.SigToPub(digest, sig)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	recovered := crypto.PubkeyToAddress(*pub)
	if recovered != wallet {
		t.Fatalf("recovered %s, want %s — typed-data shape has drifted", recovered.Hex(), wallet.Hex())
	}
}

