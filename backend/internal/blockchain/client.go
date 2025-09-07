package blockchain

import (
	"context"
	"crypto/ecdsa"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/rs/zerolog/log"
)

type BlockchainClient struct {
	client     *ethclient.Client
	privateKey *ecdsa.PrivateKey
	address    common.Address
	chainID    *big.Int
}

func NewBlockchainClient(rpcURL, privateKeyHex string, chainID int64) (*BlockchainClient, error) {
	// Connect to blockchain
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, err
	}

	// Parse private key
	privateKey, err := crypto.HexToECDSA(privateKeyHex[2:]) // Remove 0x prefix
	if err != nil {
		return nil, err
	}

	// Derive address
	address := crypto.PubkeyToAddress(privateKey.PublicKey)

	log.Info().
		Str("rpc_url", rpcURL).
		Str("address", address.Hex()).
		Int64("chain_id", chainID).
		Msg("Connected to blockchain")

	return &BlockchainClient{
		client:     client,
		privateKey: privateKey,
		address:    address,
		chainID:    big.NewInt(chainID),
	}, nil
}

func (bc *BlockchainClient) GetTransactOpts(ctx context.Context) (*bind.TransactOpts, error) {
	opts, err := bind.NewKeyedTransactorWithChainID(bc.privateKey, bc.chainID)
	if err != nil {
		return nil, err
	}

	// Get nonce
	nonce, err := bc.client.PendingNonceAt(ctx, bc.address)
	if err != nil {
		return nil, err
	}

	// Get gas price
	gasPrice, err := bc.client.SuggestGasPrice(ctx)
	if err != nil {
		return nil, err
	}

	opts.Nonce = big.NewInt(int64(nonce))
	opts.GasPrice = gasPrice
	opts.Context = ctx

	return opts, nil
}

func (bc *BlockchainClient) GetCallOpts(ctx context.Context) *bind.CallOpts {
	return &bind.CallOpts{
		Context: ctx,
	}
}

func (bc *BlockchainClient) GetAddress() common.Address {
	return bc.address
}

func (bc *BlockchainClient) GetClient() *ethclient.Client {
	return bc.client
}

func (bc *BlockchainClient) GetBalance(ctx context.Context) (*big.Int, error) {
	return bc.client.BalanceAt(ctx, bc.address, nil)
}

func (bc *BlockchainClient) Close() {
	bc.client.Close()
}
