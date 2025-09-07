package main

import (
	"bytes"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/ethereum/go-ethereum/crypto"
)

const (
	baseURL = "http://localhost:8080"

	// Sepolia tokens
	sepoliaWETH = "0x4e36a19BAD3E0eBbcAA5e3b7fDf5fCeAAbb96Fc5"

	// Amoy tokens
	amoyDAI = "0xB035b9D1baC48DB3aD6945878896543aa477E112"

	// Chain IDs
	sepoliaChainID = 11155111
	amoyChainID    = 80002

	// Private keys
	sepoliaPK = "db7dd729a0d151841ca036faf98cc378b539b5f3988a75ce15c283c1192cf21a"
	amoyPK    = "e1e81472ae2b11f7a43e008650e15343aa40e1ddebec8671684ab95399f82b33"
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

func main() {
	fmt.Println("🌉 CROSS-CHAIN OTC DEMO")
	fmt.Println("=======================")
	fmt.Println("Sepolia WETH ↔ Amoy DAI")
	fmt.Println("")

	// Create deal from Sepolia
	fmt.Println("📍 Creating deal from Sepolia:")
	fmt.Println("   Offer: 1 WETH → 2000 DAI")

	dealReq := CreateDealRequest{
		BaseToken:    sepoliaWETH,
		BaseAmount:   "1000000000000000000", // 1 WETH (18 decimals)
		QuoteToken:   amoyDAI,
		QuoteAmount:  "2000000000000000000000", // 2000 DAI (18 decimals)
		MakerChainId: sepoliaChainID,
		TakerChainId: amoyChainID,
		Visibility:   "PUBLIC",
		ExpiryHours:  24,
	}

	dealID := createDeal(dealReq, sepoliaPK)
	if dealID != "" {
		fmt.Printf("✅ Deal created: %s\n", dealID)
		fmt.Println("")
		fmt.Println("🎯 Next: Fill this deal from Amoy with 2000 DAI to get 1 WETH!")
		fmt.Printf("   Deal ID: %s\n", dealID)
	}
}

func createDeal(req CreateDealRequest, privateKey string) string {
	jsonData, _ := json.Marshal(req)

	httpReq, _ := http.NewRequest("POST", baseURL+"/api/v1/deals", bytes.NewBuffer(jsonData))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-User-Address", getAddress(privateKey))

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return ""
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("🔍 Response: %s\n", string(body))

	var apiResp struct {
		Success bool `json:"success"`
		Data    struct {
			ID string `json:"id"`
		} `json:"data"`
	}

	json.Unmarshal(body, &apiResp)
	if apiResp.Success {
		return apiResp.Data.ID
	}
	return ""
}

func getAddress(privateKeyHex string) string {
	privateKeyBytes, _ := hex.DecodeString(privateKeyHex)
	privateKey, _ := crypto.ToECDSA(privateKeyBytes)
	publicKey := privateKey.Public().(*ecdsa.PublicKey)
	return crypto.PubkeyToAddress(*publicKey).Hex()
}
