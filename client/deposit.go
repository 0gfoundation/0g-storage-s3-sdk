package client

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

// DepositParams configures a Deposit call.
type DepositParams struct {
	// RPCURL is the EVM RPC endpoint for the chain where
	// S3StorageServing is deployed.
	RPCURL string

	// S3StorageServingAddress is the deployed proxy address.
	S3StorageServingAddress common.Address

	// SponsorKey signs and pays gas for the depositForUser tx. The
	// sponsor and the user can be the same wallet (self-deposit) or
	// different (someone else funding a user).
	SponsorKey *ecdsa.PrivateKey

	// User is the address whose buffer balance is credited.
	User common.Address

	// AmountWei is the amount to deposit. Must be > 0 — the
	// contract rejects zero-value deposits.
	AmountWei *big.Int

	// WaitForReceipt, when true, blocks until the deposit tx is
	// mined and returns an error if the tx reverts. When false the
	// function returns as soon as the tx is in the mempool.
	WaitForReceipt bool
}

// depositForUserABI is the minimal ABI fragment we need. The full
// S3StorageServing contract has many more methods, but for a
// deposit we only need this one — keeping the ABI inline avoids a
// build-time dependency on the compiled artifact.
const depositForUserABI = `[{"inputs":[{"internalType":"address","name":"user","type":"address"}],"name":"depositForUser","outputs":[],"stateMutability":"payable","type":"function"}]`

// Deposit calls S3StorageServing.depositForUser(user) with msg.value
// = AmountWei. Returns the tx hash on success; if WaitForReceipt is
// true, also waits for confirmation and surfaces a reverted-tx error.
//
// The user's available_balance_wei in the gateway DB is credited
// asynchronously by the gateway's chain listener once it observes
// the UserDeposited event. After the receipt confirms, expect
// roughly one poll-interval of the gateway's chain listener before
// the deposit becomes spendable.
func Deposit(ctx context.Context, p DepositParams) (common.Hash, error) {
	if err := validateDepositParams(p); err != nil {
		return common.Hash{}, err
	}

	client, err := ethclient.DialContext(ctx, p.RPCURL)
	if err != nil {
		return common.Hash{}, fmt.Errorf("dial rpc: %w", err)
	}
	defer client.Close()

	chainID, err := client.ChainID(ctx)
	if err != nil {
		return common.Hash{}, fmt.Errorf("get chain id: %w", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(p.SponsorKey, chainID)
	if err != nil {
		return common.Hash{}, fmt.Errorf("build transactor: %w", err)
	}
	auth.Context = ctx
	auth.Value = p.AmountWei

	parsedABI, err := abi.JSON(strings.NewReader(depositForUserABI))
	if err != nil {
		return common.Hash{}, fmt.Errorf("parse abi: %w", err)
	}
	contract := bind.NewBoundContract(p.S3StorageServingAddress, parsedABI, client, client, client)

	tx, err := contract.Transact(auth, "depositForUser", p.User)
	if err != nil {
		return common.Hash{}, fmt.Errorf("send depositForUser tx: %w", err)
	}

	if !p.WaitForReceipt {
		return tx.Hash(), nil
	}

	receipt, err := bind.WaitMined(ctx, client, tx)
	if err != nil {
		return tx.Hash(), fmt.Errorf("wait for receipt: %w", err)
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return tx.Hash(), fmt.Errorf("depositForUser reverted: tx=%s", tx.Hash().Hex())
	}
	return tx.Hash(), nil
}

func validateDepositParams(p DepositParams) error {
	if p.RPCURL == "" {
		return errors.New("deposit: RPCURL required")
	}
	if (p.S3StorageServingAddress == common.Address{}) {
		return errors.New("deposit: S3StorageServingAddress required")
	}
	if p.SponsorKey == nil {
		return errors.New("deposit: SponsorKey required")
	}
	if (p.User == common.Address{}) {
		return errors.New("deposit: User required")
	}
	if p.AmountWei == nil || p.AmountWei.Sign() <= 0 {
		return errors.New("deposit: positive AmountWei required")
	}
	return nil
}
