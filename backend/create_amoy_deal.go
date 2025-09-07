package main

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	// Amoy configuration
	amoyRPC := "https://rpc-amoy.polygon.technology"
	amoyYellowOTC := "0x74e9ccD25eF5b81f3237696d87820ebfAbce7A11"

	// Deal parameters (same as Sepolia deal)
	baseToken := "0x4e36a19BAD3E0eBbcAA5e3b7fDf5fCeAAbb96Fc5"  // WETH on Sepolia
	quoteToken := "0xB035b9D1baC48DB3aD6945878896543aa477E112" // DAI on Amoy
	baseAmount := "1000000000000000000"                        // 1 WETH
	quoteAmount := "3000000000000000000000"                    // 3000 DAI

	// Private key (maker's key)
	privateKeyHex := "db7dd729a0d151841ca036faf98cc378b539b5f3988a75ce15c283c1192cf21a"

	fmt.Println("🚀 Creating deal on Amoy for cross-chain compatibility...")

	// Connect to Amoy
	client, err := ethclient.Dial(amoyRPC)
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to Amoy: %v", err))
	}
	defer client.Close()

	// Load private key
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		panic(fmt.Sprintf("Failed to load private key: %v", err))
	}

	// Get chain ID
	chainID, err := client.ChainID(context.Background())
	if err != nil {
		panic(fmt.Sprintf("Failed to get chain ID: %v", err))
	}
	fmt.Printf("✅ Connected to Amoy (Chain ID: %s)\n", chainID.String())

	// Create transactor
	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		panic(fmt.Sprintf("Failed to create transactor: %v", err))
	}

	// Get nonce
	nonce, err := client.PendingNonceAt(context.Background(), auth.From)
	if err != nil {
		panic(fmt.Sprintf("Failed to get nonce: %v", err))
	}
	auth.Nonce = big.NewInt(int64(nonce))

	// Set gas price
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		gasPrice = big.NewInt(30000000000) // 30 gwei fallback
	}
	auth.GasPrice = gasPrice

	// YellowOTC ABI
	yellowOTCABI := `[{"inputs":[{"name":"baseToken","type":"address"},{"name":"baseAmount","type":"uint256"},{"name":"quoteToken","type":"address"},{"name":"quoteAmount","type":"uint256"},{"name":"makerChainId","type":"uint256"},{"name":"takerChainId","type":"uint256"},{"name":"expiry","type":"uint256"}],"name":"createDeal","outputs":[{"name":"","type":"uint256"}],"type":"function"}]`
	parsedABI, err := abi.JSON(strings.NewReader(yellowOTCABI))
	if err != nil {
		panic(fmt.Sprintf("Failed to parse ABI: %v", err))
	}

	// Parse parameters
	baseTokenAddr := common.HexToAddress(baseToken)
	quoteTokenAddr := common.HexToAddress(quoteToken)
	baseAmountBig, _ := new(big.Int).SetString(baseAmount, 10)
	quoteAmountBig, _ := new(big.Int).SetString(quoteAmount, 10)
	expiry := big.NewInt(time.Now().Unix() + 24*3600) // 24 hours

	// Encode createDeal call
	data, err := parsedABI.Pack("createDeal",
		baseTokenAddr,
		baseAmountBig,
		quoteTokenAddr,
		quoteAmountBig,
		big.NewInt(11155111), // makerChainId (Sepolia)
		big.NewInt(80002),    // takerChainId (Amoy)
		expiry)
	if err != nil {
		panic(fmt.Sprintf("Failed to pack createDeal: %v", err))
	}

	// Create transaction
	yellowOTCAddr := common.HexToAddress(amoyYellowOTC)
	gasLimit := uint64(300000)

	tx := &types.LegacyTx{
		To:       &yellowOTCAddr,
		Value:    big.NewInt(0),
		Gas:      gasLimit,
		GasPrice: auth.GasPrice,
		Data:     data,
		Nonce:    auth.Nonce.Uint64(),
	}

	// Sign transaction
	signedTx, err := auth.Signer(auth.From, types.NewTx(tx))
	if err != nil {
		panic(fmt.Sprintf("Failed to sign transaction: %v", err))
	}

	// Send transaction
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		panic(fmt.Sprintf("Failed to send transaction: %v", err))
	}

	fmt.Printf("✅ Transaction sent: %s\n", signedTx.Hash().Hex())
	fmt.Println("⏳ Waiting for confirmation...")

	// Wait for receipt
	receipt, err := bind.WaitMined(context.Background(), client, signedTx)
	if err != nil {
		panic(fmt.Sprintf("Failed to wait for receipt: %v", err))
	}

	// Extract deal ID from logs
	var dealID *big.Int
	for _, vLog := range receipt.Logs {
		if vLog.Address == yellowOTCAddr && len(vLog.Topics) >= 2 {
			dealID = vLog.Topics[1].Big()
			break
		}
	}

	if dealID != nil {
		fmt.Printf("🎉 Deal created on Amoy! Deal ID: %s\n", dealID.String())
		fmt.Printf("📋 Transaction: %s\n", receipt.TxHash.Hex())
		fmt.Printf("⛽ Gas used: %d\n", receipt.GasUsed)

		// This should match the Sepolia deal ID for cross-chain compatibility
		fmt.Printf("\n🔗 Now you can fill this deal from Amoy using Deal ID: %s\n", dealID.String())
	} else {
		fmt.Println("❌ Failed to extract deal ID from logs")
	}
}
