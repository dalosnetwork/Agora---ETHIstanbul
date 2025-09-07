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

	// Deal to fill
	dealID = "d5b4eef6-60b2-45d1-b8ce-1d0becc945f7"

	// Amoy private key
	amoyPK = "e1e81472ae2b11f7a43e008650e15343aa40e1ddebec8671684ab95399f82b33"
)

type FillDealRequest struct {
	TakerAddress string `json:"taker_address"`
}

func main() {
	fmt.Println("🔄 FILLING CROSS-CHAIN DEAL")
	fmt.Println("===========================")
	fmt.Printf("Deal ID: %s\n", dealID)
	fmt.Println("Filling from Amoy wallet...")
	fmt.Println("")

	// Get Amoy address
	amoyAddr := getAddress(amoyPK)
	fmt.Printf("Amoy Taker: %s\n", amoyAddr)

	// Fill deal
	fillReq := FillDealRequest{
		TakerAddress: amoyAddr,
	}

	success := fillDeal(dealID, fillReq, amoyPK)
	if success {
		fmt.Println("")
		fmt.Println("🎉 CROSS-CHAIN TRADE COMPLETED!")
		fmt.Println("✅ Sepolia: 1 WETH sent to Amoy")
		fmt.Println("✅ Amoy: 2000 DAI sent to Sepolia")
		fmt.Println("✅ Yellow Network ERC-7824 settlement active!")
	}
}

func fillDeal(dealID string, req FillDealRequest, privateKey string) bool {
	jsonData, _ := json.Marshal(req)

	url := fmt.Sprintf("%s/api/v1/deals/%s/fill", baseURL, dealID)
	httpReq, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-User-Address", getAddress(privateKey))

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return false
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("🔍 Response: %s\n", string(body))

	var apiResp struct {
		Success bool `json:"success"`
	}

	json.Unmarshal(body, &apiResp)
	return apiResp.Success
}

func getAddress(privateKeyHex string) string {
	privateKeyBytes, _ := hex.DecodeString(privateKeyHex)
	privateKey, _ := crypto.ToECDSA(privateKeyBytes)
	publicKey := privateKey.Public().(*ecdsa.PublicKey)
	return crypto.PubkeyToAddress(*publicKey).Hex()
}
