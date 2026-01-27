package client

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// FundPaymentVault deposits ETH to the payment vault for a user via depositFor(user).
func FundPaymentVault(ctx context.Context, rpcURL, privateKeyHex, contractAddress, userAddress string, amountWei *big.Int) (common.Hash, error) {
	if amountWei == nil || amountWei.Sign() <= 0 {
		return common.Hash{}, fmt.Errorf("amount must be positive")
	}

	parsedKey, err := crypto.HexToECDSA(strings.TrimPrefix(privateKeyHex, "0x"))
	if err != nil {
		return common.Hash{}, fmt.Errorf("failed to parse private key: %w", err)
	}

	client, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		return common.Hash{}, fmt.Errorf("failed to connect to rpc: %w", err)
	}
	defer client.Close()

	chainID, err := client.ChainID(ctx)
	if err != nil {
		return common.Hash{}, fmt.Errorf("failed to get chain id: %w", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(parsedKey, chainID)
	if err != nil {
		return common.Hash{}, fmt.Errorf("failed to create transactor: %w", err)
	}
	auth.Context = ctx
	auth.Value = amountWei

	parsedABI, err := abi.JSON(strings.NewReader(`[{"inputs":[{"internalType":"address","name":"user","type":"address"}],"name":"depositFor","outputs":[],"stateMutability":"payable","type":"function"}]`))
	if err != nil {
		return common.Hash{}, fmt.Errorf("failed to parse abi: %w", err)
	}

	contract := bind.NewBoundContract(common.HexToAddress(contractAddress), parsedABI, client, client, client)
	tx, err := contract.Transact(auth, "depositFor", common.HexToAddress(userAddress))
	if err != nil {
		return common.Hash{}, fmt.Errorf("failed to send depositFor tx: %w", err)
	}

	return tx.Hash(), nil
}
