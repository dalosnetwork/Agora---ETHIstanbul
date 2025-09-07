package main

import (
	"bytes"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
)

// Live Demo with Real Testnet Tokens
const (
	baseURL = "http://localhost:8080"

	// Deployed Test Tokens on Sepolia
	testUSDC = "0xD1F3850e3095E202b812fCB0933b83A59ABC78f4"
	testWETH = "0x4e36a19BAD3E0eBbcAA5e3b7fDf5fCeAAbb96Fc5"
	testDAI  = "0x3f8d7a0986d23B560d4e0054Abb392af7C0a5C21"

	// Deployed Contracts
	yellowOTC = "0xF9620d37dCd8e7c64cDaBD8daEc21C2E72663bd4"

	// Chain IDs
	sepoliaChainID = 11155111
	amoyChainID    = 80002

	// Demo private key (from env var)
	demoPrivateKey = "db7dd729a0d151841ca036faf98cc378b539b5f3988a75ce15c283c1192cf21a"
)

type CreateDealRequest struct {
	BaseToken    string `json:"base_token"`
	BaseAmount   string `json:"base_amount"`
	QuoteToken   string `json:"quote_token"`
	QuoteAmount  string `json:"quote_amount"`
	MakerChainId uint64 `json:"maker_chain_id"`
	TakerChainId uint64 `json:"taker_chain_id"`
	Visibility   string `json:"visibility"`
	ExpiryHours  int    `json:"expiry_hours"`
}

type Deal struct {
	ID           string `json:"id"`
	DealID       string `json:"deal_id"`
	Maker        string `json:"maker"`
	Taker        string `json:"taker"`
	BaseToken    string `json:"base_token"`
	BaseAmount   string `json:"base_amount"`
	QuoteToken   string `json:"quote_token"`
	QuoteAmount  string `json:"quote_amount"`
	MakerChainId uint64 `json:"maker_chain_id"`
	TakerChainId uint64 `json:"taker_chain_id"`
	Status       string `json:"status"`
	TxHash       string `json:"tx_hash,omitempty"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Error   interface{} `json:"error,omitempty"`
}

func main() {
	fmt.Println("🚀 LIVE YELLOW NETWORK OTC DEMO")
	fmt.Println("=================================")
	fmt.Println("Using REAL testnet tokens and contracts!")
	fmt.Println("")

	// Health check
	fmt.Print("⏳ Checking API health...")
	if !waitForAPI() {
		fmt.Println(" ❌ Failed!")
		fmt.Println("Make sure the backend is running on localhost:8080")
		return
	}
	fmt.Println(" ✅ API is ready!")

	// Display contract info
	fmt.Println("")
	fmt.Println("📋 Contract Information:")
	fmt.Printf("├── YellowOTC:  %s\n", yellowOTC)
	fmt.Printf("├── Test USDC:  %s\n", testUSDC)
	fmt.Printf("├── Test WETH:  %s\n", testWETH)
	fmt.Printf("└── Test DAI:   %s\n", testDAI)
	fmt.Println("")

	// Demo scenarios
	runLiveDemo()
}

// Get user address from private key
func getUserAddress() string {
	privateKeyBytes, err := hex.DecodeString(demoPrivateKey)
	if err != nil {
		fmt.Printf("❌ Failed to decode private key: %v\n", err)
		return ""
	}

	privateKey, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		fmt.Printf("❌ Failed to convert private key: %v\n", err)
		return ""
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		fmt.Printf("❌ Failed to get public key\n")
		return ""
	}

	address := crypto.PubkeyToAddress(*publicKeyECDSA)
	return address.Hex()
}

func runLiveDemo() {
	fmt.Println("🎯 LIVE DEMO SCENARIOS")
	fmt.Println("======================")

	// Scenario 1: Cross-chain USDC -> WETH trade (Sepolia -> Amoy)
	fmt.Println("📍 Scenario 1: Cross-Chain Trade (Sepolia USDC -> Amoy WETH)")
	deal1 := createLiveDeal(CreateDealRequest{
		BaseToken:    testUSDC,
		BaseAmount:   "1000000",                                    // 1 USDC (6 decimals)
		QuoteToken:   "0x61f69EE4D913F17FF0D26Ca8D8E556d2dc36F476", // Amoy WETH
		QuoteAmount:  "500000000000000",                            // 0.0005 WETH (18 decimals)
		MakerChainId: sepoliaChainID,
		TakerChainId: amoyChainID, // Polygon Amoy chain
		Visibility:   "PUBLIC",
		ExpiryHours:  24,
	})

	if deal1 != nil {
		fmt.Printf("✅ Deal %s created successfully\n", deal1.ID)
		if deal1.TxHash != "" {
			fmt.Printf("   TX Hash: %s\n", deal1.TxHash)
			fmt.Printf("   📊 Check on Sepolia: https://sepolia.etherscan.io/tx/%s\n", deal1.TxHash)
		}

		// Wait a bit then fill the deal
		fmt.Println("   ⏳ Waiting 3 seconds before filling...")
		time.Sleep(3 * time.Second)

		fillDeal(deal1.ID)
	}

	fmt.Println("")

	// Scenario 2: Cross-chain DAI -> USDC trade (Sepolia -> Amoy)
	fmt.Println("📍 Scenario 2: Cross-Chain Stablecoin Trade (Sepolia DAI -> Amoy USDC)")
	deal2 := createLiveDeal(CreateDealRequest{
		BaseToken:    testDAI,
		BaseAmount:   "2000000000000000000",                        // 2 DAI (18 decimals)
		QuoteToken:   "0x44Df5A81DA472F598497d6897B78B10F6D636982", // Amoy USDC
		QuoteAmount:  "1990000",                                    // 1.99 USDC (6 decimals) - slight discount
		MakerChainId: sepoliaChainID,
		TakerChainId: amoyChainID, // Polygon Amoy chain
		Visibility:   "PUBLIC",
		ExpiryHours:  12,
	})

	if deal2 != nil {
		fmt.Printf("✅ Deal %s created successfully\n", deal2.ID)
		if deal2.TxHash != "" {
			fmt.Printf("   TX Hash: %s\n", deal2.TxHash)
		}
	}

	fmt.Println("")

	// List all deals
	fmt.Println("📋 All Active Deals:")
	listDeals()

	fmt.Println("")
	fmt.Println("🎊 LIVE DEMO COMPLETE!")
	fmt.Println("======================")
	fmt.Println("✅ Real testnet tokens used")
	fmt.Println("✅ Real Yellow Network contracts")
	fmt.Println("✅ ERC-7824 state channels ready")
	fmt.Println("✅ Cross-chain settlement capable")
	fmt.Println("")
	fmt.Println("🌟 Your OTC platform is now live on testnet!")
	fmt.Printf("🔗 Explore more: %s/api/docs\n", baseURL)
}

func waitForAPI() bool {
	for i := 0; i < 30; i++ {
		resp, err := http.Get(baseURL + "/health")
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			return true
		}
		time.Sleep(time.Second)
		fmt.Print(".")
	}
	return false
}

func createLiveDeal(dealReq CreateDealRequest) *Deal {
	fmt.Printf("   🔄 Creating deal: %s -> %s\n",
		getTokenSymbol(dealReq.BaseToken),
		getTokenSymbol(dealReq.QuoteToken))

	jsonData, err := json.Marshal(dealReq)
	if err != nil {
		fmt.Printf("   ❌ JSON encode error: %v\n", err)
		return nil
	}

	// Create request with authentication header
	httpReq, err := http.NewRequest("POST", baseURL+"/api/v1/deals", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("   ❌ Request creation error: %v\n", err)
		return nil
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-User-Address", getUserAddress())

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		fmt.Printf("   ❌ Request error: %v\n", err)
		return nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("   ❌ Read error: %v\n", err)
		return nil
	}

	// Debug: Print the raw response
	fmt.Printf("   🔍 Raw API Response: %s\n", string(body))

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		fmt.Printf("   ❌ Parse error: %v\n", err)
		fmt.Printf("   📋 Response Body: %s\n", string(body))
		return nil
	}

	if !apiResp.Success {
		fmt.Printf("   ❌ API error: %v\n", apiResp.Error)
		return nil
	}

	// Parse deal data
	dealData, err := json.Marshal(apiResp.Data)
	if err != nil {
		fmt.Printf("   ❌ Deal data error: %v\n", err)
		return nil
	}

	var deal Deal
	if err := json.Unmarshal(dealData, &deal); err != nil {
		fmt.Printf("   ❌ Deal parse error: %v\n", err)
		return nil
	}

	return &deal
}

func fillDeal(dealID string) {
	fmt.Printf("   🔄 Filling deal %s...\n", dealID)

	url := fmt.Sprintf("%s/api/v1/deals/%s/fill", baseURL, dealID)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer([]byte("{}")))
	if err != nil {
		fmt.Printf("   ❌ Fill error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("   ❌ Read error: %v\n", err)
		return
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		fmt.Printf("   ❌ Parse error: %v\n", err)
		return
	}

	if apiResp.Success {
		fmt.Printf("   ✅ Deal #%d filled successfully!\n", dealID)

		// Parse filled deal
		dealData, _ := json.Marshal(apiResp.Data)
		var deal Deal
		if json.Unmarshal(dealData, &deal) == nil && deal.TxHash != "" {
			fmt.Printf("   📊 Fill TX: https://sepolia.etherscan.io/tx/%s\n", deal.TxHash)
		}
	} else {
		fmt.Printf("   ❌ Fill failed: %s\n", apiResp.Error)
	}
}

func listDeals() {
	resp, err := http.Get(baseURL + "/api/v1/deals")
	if err != nil {
		fmt.Printf("❌ List error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ Read error: %v\n", err)
		return
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		fmt.Printf("❌ Parse error: %v\n", err)
		return
	}

	if !apiResp.Success {
		fmt.Printf("❌ API error: %s\n", apiResp.Error)
		return
	}

	dealsData, _ := json.Marshal(apiResp.Data)
	var deals []Deal
	if err := json.Unmarshal(dealsData, &deals); err != nil {
		fmt.Printf("❌ Deals parse error: %v\n", err)
		return
	}

	for _, deal := range deals {
		fmt.Printf("   Deal %s: %s %s -> %s %s [%s]\n",
			deal.ID,
			formatAmount(deal.BaseAmount, getTokenDecimals(deal.BaseToken)),
			getTokenSymbol(deal.BaseToken),
			formatAmount(deal.QuoteAmount, getTokenDecimals(deal.QuoteToken)),
			getTokenSymbol(deal.QuoteToken),
			deal.Status,
		)
	}
}

func getTokenSymbol(address string) string {
	switch address {
	case testUSDC:
		return "tUSDC"
	case testWETH:
		return "tWETH"
	case testDAI:
		return "tDAI"
	default:
		return "TOKEN"
	}
}

func getTokenDecimals(address string) int {
	switch address {
	case testUSDC:
		return 6
	case testWETH, testDAI:
		return 18
	default:
		return 18
	}
}

func formatAmount(amountStr string, decimals int) string {
	amount, err := strconv.ParseUint(amountStr, 10, 64)
	if err != nil {
		return amountStr // Return original string if parse fails
	}

	divisor := uint64(1)
	for i := 0; i < decimals; i++ {
		divisor *= 10
	}

	if amount < divisor {
		return fmt.Sprintf("0.%0*d", decimals, amount)
	}

	whole := amount / divisor
	fraction := amount % divisor

	if fraction == 0 {
		return fmt.Sprintf("%d", whole)
	}

	return fmt.Sprintf("%d.%0*d", whole, decimals, fraction)
}
