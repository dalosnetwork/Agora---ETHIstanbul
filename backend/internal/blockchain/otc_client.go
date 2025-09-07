package blockchain

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/rs/zerolog/log"
)

// OTCClient handles real on-chain OTC operations
type OTCClient struct {
	sepoliaClient *ethclient.Client
	amoyClient    *ethclient.Client
	privateKey    *ecdsa.PrivateKey

	// Contract addresses
	sepoliaYellowOTC common.Address
	amoyYellowOTC    common.Address

	// Test token addresses
	sepoliaWETH common.Address
	sepoliaDAI  common.Address
	amoyWETH    common.Address
	amoyDAI     common.Address
}

// NewOTCClient creates a new OTC client for real on-chain operations
func NewOTCClient(
	sepoliaRPC, amoyRPC string,
	privateKeyHex string,
	sepoliaYellowOTC, amoyYellowOTC string,
	sepoliaWETH, sepoliaDAI, amoyWETH, amoyDAI string,
) (*OTCClient, error) {

	// Parse private key
	privateKey, err := crypto.HexToECDSA(privateKeyHex[2:]) // Remove 0x prefix
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	// Connect to Sepolia
	log.Info().Str("sepolia_rpc", sepoliaRPC).Msg("🔗 Connecting to Sepolia RPC")
	sepoliaClient, err := ethclient.Dial(sepoliaRPC)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Sepolia: %w", err)
	}

	// Test Sepolia connection immediately
	sepoliaChainID, err := sepoliaClient.ChainID(context.Background())
	if err != nil {
		log.Error().Err(err).Msg("Failed to get Sepolia chain ID")
	} else {
		log.Info().Uint64("sepolia_chain_id", sepoliaChainID.Uint64()).Msg("✅ Sepolia connection verified")
	}

	// Connect to Amoy
	amoyClient, err := ethclient.Dial(amoyRPC)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Amoy: %w", err)
	}

	return &OTCClient{
		sepoliaClient:    sepoliaClient,
		amoyClient:       amoyClient,
		privateKey:       privateKey,
		sepoliaYellowOTC: common.HexToAddress(sepoliaYellowOTC),
		amoyYellowOTC:    common.HexToAddress(amoyYellowOTC),
		sepoliaWETH:      common.HexToAddress(sepoliaWETH),
		sepoliaDAI:       common.HexToAddress(sepoliaDAI),
		amoyWETH:         common.HexToAddress(amoyWETH),
		amoyDAI:          common.HexToAddress(amoyDAI),
	}, nil
}

// CreateDealResult contains the result of creating a deal on-chain
type CreateDealResult struct {
	Transaction    *types.Transaction
	ContractDealID *big.Int
}

// CreateDealOnChain creates a deal on the maker's chain
func (c *OTCClient) CreateDealOnChain(ctx context.Context, dealID string, params CreateDealParams) (*CreateDealResult, error) {
	log.Info().
		Str("deal_id", dealID).
		Uint64("maker_chain", params.MakerChainID).
		Msg("Creating deal on-chain")

	var client *ethclient.Client
	var yellowOTC common.Address

	// Select chain
	if params.MakerChainID == 11155111 { // Sepolia
		client = c.sepoliaClient
		yellowOTC = c.sepoliaYellowOTC
	} else if params.MakerChainID == 80002 { // Amoy
		client = c.amoyClient
		yellowOTC = c.amoyYellowOTC
	} else {
		return nil, fmt.Errorf("unsupported maker chain ID: %d", params.MakerChainID)
	}

	// Get chain ID for transaction
	chainID, err := client.ChainID(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %w", err)
	}

	// Create transactor
	auth, err := bind.NewKeyedTransactorWithChainID(c.privateKey, chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to create transactor: %w", err)
	}

	// Set nonce from account (force fresh nonce with retry)
	fromAddress := auth.From
	var nonce uint64

	// Get the latest nonce from blockchain (force fresh)
	nonce, err = client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get nonce: %w", err)
	}

	// Get confirmed nonce as backup
	confirmedNonce, err := client.NonceAt(ctx, fromAddress, nil)
	if err == nil && confirmedNonce > nonce {
		nonce = confirmedNonce
		log.Warn().
			Uint64("pending_nonce", nonce).
			Uint64("confirmed_nonce", confirmedNonce).
			Msg("⚠️ Using confirmed nonce as it's higher than pending")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get nonce after retries: %w", err)
	}

	log.Info().
		Uint64("pending_nonce", nonce).
		Str("address", fromAddress.Hex()).
		Msg("🔄 Using fresh nonce for transaction")

	auth.Nonce = big.NewInt(int64(nonce))

	// Set gas price
	gasPrice, err := client.SuggestGasPrice(ctx)
	if err != nil {
		gasPrice = big.NewInt(20000000000) // 20 gwei fallback
	}
	auth.GasPrice = gasPrice

	// Create deal on YellowOTC contract (simplified without abigen)
	log.Info().
		Str("contract", yellowOTC.Hex()).
		Str("base_token", params.BaseToken).
		Str("base_amount", params.BaseAmount).
		Str("auth_from", auth.From.Hex()).
		Msg("Creating deal on YellowOTC contract")

	// Parse parameters for YellowOTC.createDeal call
	baseTokenAddr := common.HexToAddress(params.BaseToken)
	quoteTokenAddr := common.HexToAddress(params.QuoteToken)
	baseAmount, ok := new(big.Int).SetString(params.BaseAmount, 10)
	if !ok {
		return nil, fmt.Errorf("invalid base amount: %s", params.BaseAmount)
	}
	quoteAmount, ok := new(big.Int).SetString(params.QuoteAmount, 10)
	if !ok {
		return nil, fmt.Errorf("invalid quote amount: %s", params.QuoteAmount)
	}

	// Check allowance AND balance first to debug the issue - FORCED LOG
	log.Info().
		Str("token", baseTokenAddr.Hex()).
		Str("owner", auth.From.Hex()).
		Str("spender", yellowOTC.Hex()).
		Str("required", baseAmount.String()).
		Msg("🔍 DEBUG: About to check allowance and balance")

	// Test RPC connection
	rpcChainID, err := client.ChainID(ctx)
	if err != nil {
		log.Error().Err(err).Msg("❌ RPC CONNECTION FAILED")
		return nil, fmt.Errorf("RPC connection failed: %w", err)
	} else {
		log.Info().Uint64("chain_id", rpcChainID.Uint64()).Msg("✅ RPC CONNECTION OK")
	}

	// First check balance
	erc20BalanceABI := `[{"inputs":[{"name":"account","type":"address"}],"name":"balanceOf","outputs":[{"name":"","type":"uint256"}],"type":"function","stateMutability":"view"}]`
	balanceABI, err := abi.JSON(strings.NewReader(erc20BalanceABI))
	if err != nil {
		log.Error().Err(err).Msg("Failed to parse balance ABI")
	} else {
		balanceData, err := balanceABI.Pack("balanceOf", auth.From)
		if err != nil {
			log.Error().Err(err).Msg("Failed to pack balance call")
		} else {
			balanceResult, err := client.CallContract(ctx, ethereum.CallMsg{
				To:   &baseTokenAddr,
				Data: balanceData,
			}, nil)
			if err != nil {
				log.Error().Err(err).Msg("Failed to call balance")
			} else if len(balanceResult) >= 32 {
				balance := new(big.Int).SetBytes(balanceResult)
				log.Info().
					Str("token", baseTokenAddr.Hex()).
					Str("owner", auth.From.Hex()).
					Str("balance", balance.String()).
					Str("required", baseAmount.String()).
					Bool("sufficient", balance.Cmp(baseAmount) >= 0).
					Msg("💰 BALANCE CHECK RESULT")
			} else {
				log.Error().Int("result_length", len(balanceResult)).Msg("Invalid balance result length")
			}
		}
	}

	erc20AllowanceABI := `[{"inputs":[{"name":"owner","type":"address"},{"name":"spender","type":"address"}],"name":"allowance","outputs":[{"name":"","type":"uint256"}],"type":"function","stateMutability":"view"}]`
	allowanceABI, err := abi.JSON(strings.NewReader(erc20AllowanceABI))
	if err != nil {
		log.Error().Err(err).Msg("Failed to parse allowance ABI")
	} else {
		allowanceData, err := allowanceABI.Pack("allowance", auth.From, yellowOTC)
		if err != nil {
			log.Error().Err(err).Msg("Failed to pack allowance call")
		} else {
			allowanceResult, err := client.CallContract(ctx, ethereum.CallMsg{
				To:   &baseTokenAddr,
				Data: allowanceData,
			}, nil)
			if err != nil {
				log.Error().Err(err).Msg("Failed to call allowance")
			} else if len(allowanceResult) >= 32 {
				allowance := new(big.Int).SetBytes(allowanceResult)
				log.Info().
					Str("token", baseTokenAddr.Hex()).
					Str("owner", auth.From.Hex()).
					Str("spender", yellowOTC.Hex()).
					Str("allowance", allowance.String()).
					Str("required", baseAmount.String()).
					Bool("sufficient", allowance.Cmp(baseAmount) >= 0).
					Msg("🎯 ALLOWANCE CHECK RESULT")
			} else {
				log.Error().Int("result_length", len(allowanceResult)).Msg("Invalid allowance result length")
			}
		}
	}

	// Call YellowOTC.createDeal instead of direct transferFrom
	// This assumes user has already approved YellowOTC to spend their base token (done in frontend)
	yellowOTCABI := `[{"inputs":[{"name":"baseToken","type":"address"},{"name":"baseAmount","type":"uint256"},{"name":"quoteToken","type":"address"},{"name":"quoteAmount","type":"uint256"},{"name":"makerChainId","type":"uint256"},{"name":"takerChainId","type":"uint256"},{"name":"expiry","type":"uint256"}],"name":"createDeal","outputs":[{"name":"","type":"uint256"}],"type":"function"}]`
	parsedABI, err := abi.JSON(strings.NewReader(yellowOTCABI))
	if err != nil {
		return nil, fmt.Errorf("failed to parse YellowOTC ABI: %w", err)
	}

	// Calculate expiry (24 hours from now)
	expiry := big.NewInt(time.Now().Unix() + 24*3600)

	// Encode createDeal call data
	data, err := parsedABI.Pack("createDeal",
		baseTokenAddr,
		baseAmount,
		quoteTokenAddr,
		quoteAmount,
		big.NewInt(int64(params.MakerChainID)),
		big.NewInt(int64(params.TakerChainID)),
		expiry)
	if err != nil {
		return nil, fmt.Errorf("failed to pack createDeal: %w", err)
	}

	// Estimate gas
	gasLimit, err := client.EstimateGas(ctx, ethereum.CallMsg{
		From: auth.From,
		To:   &yellowOTC,
		Data: data,
	})
	if err != nil {
		gasLimit = 200000 // Higher fallback gas limit for contract call
	}

	// Create transaction
	tx := &types.LegacyTx{
		To:       &yellowOTC,
		Value:    big.NewInt(0),
		Gas:      gasLimit,
		GasPrice: auth.GasPrice,
		Data:     data,
		Nonce:    auth.Nonce.Uint64(),
	}

	// Sign and send transaction
	signedTx, err := auth.Signer(auth.From, types.NewTx(tx))
	if err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}

	err = client.SendTransaction(ctx, signedTx)
	if err != nil {
		return nil, fmt.Errorf("failed to send transaction: %w", err)
	}

	// Wait for transaction receipt to get deal ID from logs
	var contractDealID *big.Int
	receipt, err := bind.WaitMined(ctx, client, signedTx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to wait for transaction receipt")
	} else if len(receipt.Logs) > 0 {
		// Parse DealCreated event logs to extract deal ID
		// DealCreated(uint256 indexed dealId, address indexed maker, ...)
		// Topics[0] = event signature hash
		// Topics[1] = dealId (indexed)
		// Topics[2] = maker address (indexed)

		for _, vLog := range receipt.Logs {
			// Check if this is from YellowOTC contract
			if vLog.Address == yellowOTC && len(vLog.Topics) >= 3 {
				// Topics[1] should be the deal ID
				dealIDFromLog := vLog.Topics[1].Big()
				makerFromLog := common.BytesToAddress(vLog.Topics[2].Bytes())

				// Verify this is the correct maker
				if makerFromLog == auth.From {
					contractDealID = dealIDFromLog
					log.Info().
						Str("deal_id_from_contract", dealIDFromLog.String()).
						Str("maker_verified", makerFromLog.Hex()).
						Str("contract_address", vLog.Address.Hex()).
						Msg("📋 Contract Deal ID extracted from DealCreated event")
					break // Use first valid deal ID
				} else {
					log.Warn().
						Str("expected_maker", auth.From.Hex()).
						Str("log_maker", makerFromLog.Hex()).
						Msg("⚠️ Maker mismatch in DealCreated event")
				}
			}
		}

		if contractDealID == nil {
			log.Error().
				Int("log_count", len(receipt.Logs)).
				Str("contract", yellowOTC.Hex()).
				Msg("❌ Failed to extract deal ID from any logs")
		}
	}

	log.Info().
		Str("tx_hash", signedTx.Hash().Hex()).
		Str("from", auth.From.Hex()).
		Str("to", yellowOTC.Hex()).
		Str("base_token", baseTokenAddr.Hex()).
		Str("amount", baseAmount.String()).
		Msg("Deal created on YellowOTC contract")

	return &CreateDealResult{
		Transaction:    signedTx,
		ContractDealID: contractDealID,
	}, nil
}

// FillDealOnChain fills a deal on the taker's chain
func (c *OTCClient) FillDealOnChain(ctx context.Context, dealID *big.Int, takerChainID uint64) (*types.Transaction, error) {
	log.Info().
		Str("deal_id", dealID.String()).
		Uint64("taker_chain", takerChainID).
		Msg("Filling deal on-chain")

	var client *ethclient.Client
	var yellowOTC common.Address

	// Select chain
	if takerChainID == 11155111 { // Sepolia
		client = c.sepoliaClient
		yellowOTC = c.sepoliaYellowOTC
	} else if takerChainID == 80002 { // Amoy
		client = c.amoyClient
		yellowOTC = c.amoyYellowOTC
	} else {
		return nil, fmt.Errorf("unsupported taker chain ID: %d", takerChainID)
	}

	// Get chain ID for transaction
	chainID, err := client.ChainID(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %w", err)
	}

	// Create transactor
	auth, err := bind.NewKeyedTransactorWithChainID(c.privateKey, chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to create transactor: %w", err)
	}

	// Set nonce and gas price for FillDeal
	nonce, err := client.PendingNonceAt(ctx, auth.From)
	if err != nil {
		return nil, fmt.Errorf("failed to get nonce: %w", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))

	gasPrice, err := client.SuggestGasPrice(ctx)
	if err != nil {
		gasPrice = big.NewInt(20000000000) // 20 gwei fallback
	}
	auth.GasPrice = gasPrice

	// Fill deal on YellowOTC contract - taker transfers quote token
	log.Info().
		Str("contract", yellowOTC.Hex()).
		Str("deal_id", dealID.String()).
		Str("auth_from", auth.From.Hex()).
		Msg("Filling deal - taker transfers quote token")

	// For now: Transfer quote token from taker to maker
	// In a real implementation, this would call the YellowOTC.fillOnTakerChain method
	// But for demonstration, we'll do a simple ERC20 transfer

	var quoteTokenAddr common.Address
	var quoteAmount *big.Int

	// Determine quote token and amount based on chain
	if takerChainID == 80002 { // Amoy - DAI
		quoteTokenAddr = c.amoyDAI
		quoteAmount, _ = new(big.Int).SetString("2000000000000000000000", 10) // 2000 DAI
	} else if takerChainID == 11155111 { // Sepolia - WETH
		quoteTokenAddr = c.sepoliaWETH
		quoteAmount, _ = new(big.Int).SetString("1000000000000000000", 10) // 1 WETH
	} else {
		return nil, fmt.Errorf("unsupported taker chain: %d", takerChainID)
	}

	// ERC20 transfer ABI
	erc20ABI := `[{"inputs":[{"name":"to","type":"address"},{"name":"amount","type":"uint256"}],"name":"transfer","outputs":[{"name":"","type":"bool"}],"type":"function"}]`
	parsedABI, err := abi.JSON(strings.NewReader(erc20ABI))
	if err != nil {
		return nil, fmt.Errorf("failed to parse ERC20 ABI: %w", err)
	}

	// For demo: transfer to a demo address (in real implementation, this would be the maker)
	demoRecipient := common.HexToAddress("0x866342894AC9e6327f7ddE41960DCB75e57cC20D") // Maker address

	// Encode transfer call data
	data, err := parsedABI.Pack("transfer", demoRecipient, quoteAmount)
	if err != nil {
		return nil, fmt.Errorf("failed to pack transfer: %w", err)
	}

	// Estimate gas
	gasLimit, err := client.EstimateGas(ctx, ethereum.CallMsg{
		From: auth.From,
		To:   &quoteTokenAddr,
		Data: data,
	})
	if err != nil {
		gasLimit = 100000 // Fallback gas limit
	}

	// Create transaction
	tx := &types.LegacyTx{
		To:       &quoteTokenAddr,
		Value:    big.NewInt(0),
		Gas:      gasLimit,
		GasPrice: auth.GasPrice,
		Data:     data,
		Nonce:    auth.Nonce.Uint64(),
	}

	// Sign and send transaction
	signedTx, err := auth.Signer(auth.From, types.NewTx(tx))
	if err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}

	err = client.SendTransaction(ctx, signedTx)
	if err != nil {
		return nil, fmt.Errorf("failed to send transaction: %w", err)
	}

	log.Info().
		Str("tx_hash", signedTx.Hash().Hex()).
		Str("from", auth.From.Hex()).
		Str("to", demoRecipient.Hex()).
		Str("amount", quoteAmount.String()).
		Msg("Quote token transferred to maker")

	return signedTx, nil
}

// ReleaseBaseOnMakerChain releases base token to taker after quote payment
func (c *OTCClient) ReleaseBaseOnMakerChain(ctx context.Context, dealID *big.Int, taker common.Address, makerChainID uint64) (*types.Transaction, error) {
	log.Info().
		Str("deal_id", dealID.String()).
		Str("taker", taker.Hex()).
		Uint64("maker_chain", makerChainID).
		Msg("Releasing base token on maker chain")

	var client *ethclient.Client
	var yellowOTC common.Address

	// Select chain
	if makerChainID == 11155111 { // Sepolia
		client = c.sepoliaClient
		yellowOTC = c.sepoliaYellowOTC
	} else if makerChainID == 80002 { // Amoy
		client = c.amoyClient
		yellowOTC = c.amoyYellowOTC
	} else {
		return nil, fmt.Errorf("unsupported maker chain ID: %d", makerChainID)
	}

	// Get chain ID for transaction
	chainID, err := client.ChainID(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %w", err)
	}

	// Create transactor
	auth, err := bind.NewKeyedTransactorWithChainID(c.privateKey, chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to create transactor: %w", err)
	}

	// Set nonce and gas price for ReleaseBase
	nonce, err := client.PendingNonceAt(ctx, auth.From)
	if err != nil {
		return nil, fmt.Errorf("failed to get nonce: %w", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))

	gasPrice, err := client.SuggestGasPrice(ctx)
	if err != nil {
		gasPrice = big.NewInt(20000000000) // 20 gwei fallback
	}
	auth.GasPrice = gasPrice

	// TODO: Call releaseBaseOnMakerChain on YellowOTC contract
	log.Info().
		Str("contract", yellowOTC.Hex()).
		Str("deal_id", dealID.String()).
		Str("taker", taker.Hex()).
		Str("auth_from", auth.From.Hex()).
		Msg("Would call YellowOTC.releaseBaseOnMakerChain()")

	return &types.Transaction{}, nil
}

// CreateDealParams represents parameters for creating a deal
type CreateDealParams struct {
	BaseToken    string
	BaseAmount   string
	QuoteToken   string
	QuoteAmount  string
	MakerChainID uint64
	TakerChainID uint64
	Expiry       *big.Int
}

// Close closes all client connections
func (c *OTCClient) Close() {
	if c.sepoliaClient != nil {
		c.sepoliaClient.Close()
	}
	if c.amoyClient != nil {
		c.amoyClient.Close()
	}
}
