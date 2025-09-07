package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	baseURL = "http://localhost:3000/api/v1"

	// Demo addresses
	makerAddr = "0x1234567890123456789012345678901234567890"
	takerAddr = "0x9876543210987654321098765432109876543210"

	// Token addresses (example)
	wethAddr = "0x7ceB23fD6bC0adD59E62ac25578270cFf1b9f619" // WETH on Polygon
	daiAddr  = "0x6B175474E89094C44Da98b954EedeAC495271d0F" // DAI on Ethereum
)

type APIResponse struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data,omitempty"`
	Error   *APIError       `json:"error,omitempty"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

type Deal struct {
	ID           string    `json:"id"`
	Maker        string    `json:"maker"`
	BaseToken    string    `json:"base_token"`
	BaseAmount   string    `json:"base_amount"`
	QuoteToken   string    `json:"quote_token"`
	QuoteAmount  string    `json:"quote_amount"`
	MakerChainID int64     `json:"maker_chain_id"`
	TakerChainID int64     `json:"taker_chain_id"`
	Visibility   string    `json:"visibility"`
	Status       string    `json:"status"`
	Taker        *string   `json:"taker,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	Expiry       time.Time `json:"expiry"`
}

type CreateDealRequest struct {
	BaseToken    string   `json:"base_token"`
	BaseAmount   string   `json:"base_amount"`
	QuoteToken   string   `json:"quote_token"`
	QuoteAmount  string   `json:"quote_amount"`
	MakerChainID int64    `json:"maker_chain_id"`
	TakerChainID int64    `json:"taker_chain_id"`
	Visibility   string   `json:"visibility"`
	Whitelist    []string `json:"whitelist"`
	ExpiryHours  int      `json:"expiry_hours"`
}

type FillDealRequest struct {
	TakerAddress string `json:"taker_address"`
	QuoteProof   string `json:"quote_proof,omitempty"`
}

func main() {
	fmt.Println("🚀 Agora Cross-Chain OTC Platform Demo")
	fmt.Println("=====================================")

	// Wait for API to be ready
	fmt.Print("⏳ Waiting for API to be ready...")
	if !waitForAPI() {
		fmt.Println(" ❌ Failed!")
		fmt.Println("Make sure the API server is running on localhost:3000")
		os.Exit(1)
	}
	fmt.Println(" ✅ Ready!")

	// Step 1: Health Check
	fmt.Println("\n📊 Step 1: Health Check")
	if !healthCheck() {
		fmt.Println("❌ Health check failed")
		os.Exit(1)
	}
	fmt.Println("✅ System is healthy")

	// Step 2: Create Deal
	fmt.Println("\n📝 Step 2: Create Deal (1 WETH → 4000 DAI)")
	dealID, err := createDeal()
	if err != nil {
		fmt.Printf("❌ Failed to create deal: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Deal created with ID: %s\n", dealID)

	// Step 3: List Deals
	fmt.Println("\n📋 Step 3: List Public Deals")
	deals, err := listDeals()
	if err != nil {
		fmt.Printf("❌ Failed to list deals: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Found %d public deals\n", len(deals))

	// Show our deal
	for _, deal := range deals {
		if deal.ID == dealID {
			fmt.Printf("   📍 Our deal: %s → %s (%s)\n",
				formatAmount(deal.BaseAmount, "WETH"),
				formatAmount(deal.QuoteAmount, "DAI"),
				deal.Status)
		}
	}

	// Step 4: Get Deal Details
	fmt.Println("\n🔍 Step 4: Get Deal Details")
	deal, err := getDeal(dealID)
	if err != nil {
		fmt.Printf("❌ Failed to get deal: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Deal details retrieved\n")
	printDealInfo(deal)

	// Step 5: Fill Deal
	fmt.Println("\n💰 Step 5: Fill Deal")
	err = fillDeal(dealID)
	if err != nil {
		fmt.Printf("❌ Failed to fill deal: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✅ Deal filled successfully")

	// Step 6: Check Updated Status
	fmt.Println("\n🔄 Step 6: Check Updated Deal Status")
	deal, err = getDeal(dealID)
	if err != nil {
		fmt.Printf("❌ Failed to get updated deal: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Deal status: %s\n", deal.Status)
	if deal.Taker != nil {
		fmt.Printf("   👤 Taker: %s\n", *deal.Taker)
	}

	// Step 7: Request Settlement
	fmt.Println("\n🤝 Step 7: Request Settlement")
	err = requestSettlement(dealID)
	if err != nil {
		fmt.Printf("❌ Failed to request settlement: %v\n", err)
		// Don't exit, settlement might not be fully implemented
		fmt.Println("⚠️  Settlement feature may still be in development")
	} else {
		fmt.Println("✅ Settlement requested")
	}

	// Step 8: Check Settlement Status
	fmt.Println("\n📈 Step 8: Check Settlement Status")
	err = checkSettlement(dealID)
	if err != nil {
		fmt.Printf("⚠️  Settlement status check failed: %v\n", err)
		fmt.Println("   This is expected if settlement is still processing")
	}

	fmt.Println("\n🎉 Demo completed successfully!")
	fmt.Println("\nDemo Summary:")
	fmt.Printf("   🆔 Deal ID: %s\n", dealID)
	fmt.Printf("   💼 Trade: 1 WETH (Polygon) → 4000 DAI (Ethereum)\n")
	fmt.Printf("   👨‍💼 Maker: %s\n", makerAddr)
	fmt.Printf("   👨‍💻 Taker: %s\n", takerAddr)
	fmt.Printf("   💰 Fee: 0.1%% (4 DAI)\n")
	fmt.Printf("   🌐 Cross-chain: Polygon → Ethereum\n")
	fmt.Printf("   🔗 State Channel: ERC-7824 (Yellow Network)\n")
}

func waitForAPI() bool {
	for i := 0; i < 30; i++ {
		resp, err := http.Get("http://localhost:3000/health")
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			return true
		}
		time.Sleep(time.Second)
		fmt.Print(".")
	}
	return false
}

func healthCheck() bool {
	resp, err := http.Get("http://localhost:3000/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == 200
}

func createDeal() (string, error) {
	req := CreateDealRequest{
		BaseToken:    wethAddr,
		BaseAmount:   "1000000000000000000", // 1 WETH
		QuoteToken:   daiAddr,
		QuoteAmount:  "4000000000000000000000", // 4000 DAI
		MakerChainID: 137,                      // Polygon
		TakerChainID: 1,                        // Ethereum
		Visibility:   "PUBLIC",
		Whitelist:    []string{},
		ExpiryHours:  24,
	}

	var deal Deal
	err := makeRequest("POST", "/deals", req, &deal, makerAddr)
	if err != nil {
		return "", err
	}

	return deal.ID, nil
}

func listDeals() ([]Deal, error) {
	var response struct {
		Deals []Deal `json:"deals"`
		Total int    `json:"total"`
	}
	err := makeRequest("GET", "/deals?visibility=PUBLIC&status=PENDING", nil, &response, "")
	return response.Deals, err
}

func getDeal(dealID string) (*Deal, error) {
	var deal Deal
	err := makeRequest("GET", "/deals/"+dealID, nil, &deal, makerAddr)
	if err != nil {
		return nil, err
	}
	return &deal, nil
}

func fillDeal(dealID string) error {
	req := map[string]interface{}{
		"deal_id": dealID,
		"taker":   takerAddr,
		"proof":   "0x1234567890abcdef", // Demo proof
	}

	var result map[string]interface{}
	return makeRequest("POST", "/deals/fill", req, &result, takerAddr)
}

func requestSettlement(dealID string) error {
	req := map[string]interface{}{
		"deal_id": dealID,
		"proof":   "0xabcdef1234567890",
	}

	var result map[string]interface{}
	return makeRequest("POST", "/settlements", req, &result, makerAddr)
}

func checkSettlement(dealID string) error {
	var result map[string]interface{}
	return makeRequest("GET", "/settlements/deal/"+dealID, nil, &result, "")
}

func makeRequest(method, path string, reqBody interface{}, respBody interface{}, userAddr string) error {
	var body io.Reader
	if reqBody != nil {
		jsonData, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("failed to marshal request: %w", err)
		}
		body = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, baseURL+path, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if userAddr != "" {
		req.Header.Set("X-User-Address", userAddr)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var apiResp APIResponse
		if err := json.Unmarshal(respData, &apiResp); err == nil && apiResp.Error != nil {
			return fmt.Errorf("API error (%d): %s - %s", resp.StatusCode, apiResp.Error.Code, apiResp.Error.Message)
		}
		return fmt.Errorf("HTTP error %d: %s", resp.StatusCode, string(respData))
	}

	var apiResp APIResponse
	if err := json.Unmarshal(respData, &apiResp); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if !apiResp.Success {
		if apiResp.Error != nil {
			return fmt.Errorf("API error: %s - %s", apiResp.Error.Code, apiResp.Error.Message)
		}
		return fmt.Errorf("API returned success=false")
	}

	if respBody != nil && apiResp.Data != nil {
		if err := json.Unmarshal(apiResp.Data, respBody); err != nil {
			return fmt.Errorf("failed to unmarshal data: %w", err)
		}
	}

	return nil
}

func printDealInfo(deal *Deal) {
	fmt.Printf("   🆔 ID: %s\n", deal.ID)
	fmt.Printf("   👨‍💼 Maker: %s\n", deal.Maker)
	fmt.Printf("   💎 Base: %s %s (Chain %d)\n", formatAmount(deal.BaseAmount, "WETH"), "WETH", deal.MakerChainID)
	fmt.Printf("   💰 Quote: %s %s (Chain %d)\n", formatAmount(deal.QuoteAmount, "DAI"), "DAI", deal.TakerChainID)
	fmt.Printf("   👁️  Visibility: %s\n", deal.Visibility)
	fmt.Printf("   📊 Status: %s\n", deal.Status)
	fmt.Printf("   ⏰ Expires: %s\n", deal.Expiry.Format("2006-01-02 15:04:05"))
	if deal.Taker != nil {
		fmt.Printf("   👨‍💻 Taker: %s\n", *deal.Taker)
	}
}

func formatAmount(amount, symbol string) string {
	// Simple formatting for demo - just show first few digits
	if len(amount) > 18 {
		return amount[:len(amount)-18] + " " + symbol
	}
	return "0 " + symbol
}
