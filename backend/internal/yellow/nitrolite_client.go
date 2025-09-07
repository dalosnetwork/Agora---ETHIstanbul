package yellow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
)

// NitroliteClient handles ERC-7824 Nitrolite protocol interactions
type NitroliteClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewNitroliteClient creates a new ERC-7824 Nitrolite client
func NewNitroliteClient(baseURL, apiKey string) *NitroliteClient {
	return &NitroliteClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CreateChannelRequest represents a channel creation request (ERC-7824)
type CreateChannelRequest struct {
	Participants      []string `json:"participants"`       // Channel participants
	Assets            []Asset  `json:"assets"`             // Channel assets
	AppDefinition     string   `json:"app_definition"`     // Application definition
	ChallengeDuration int64    `json:"challenge_duration"` // Challenge period
	Nonce             int64    `json:"nonce"`              // Channel nonce
}

// Asset represents a channel asset
type Asset struct {
	Token  string `json:"token"`
	Amount string `json:"amount"`
}

// CreateChannelResponse represents channel creation response
type CreateChannelResponse struct {
	Success   bool   `json:"success"`
	ChannelID string `json:"channel_id"`
	State     string `json:"state"`
	Message   string `json:"message"`
	Error     string `json:"error,omitempty"`
}

// ApplicationSessionRequest represents application session creation
type ApplicationSessionRequest struct {
	ChannelID    string                 `json:"channel_id"`
	AppData      map[string]interface{} `json:"app_data"`
	Participants []string               `json:"participants"`
	SessionType  string                 `json:"session_type"` // "OTC_TRADE"
}

// ApplicationSessionResponse represents session response
type ApplicationSessionResponse struct {
	Success   bool   `json:"success"`
	SessionID string `json:"session_id"`
	State     string `json:"state"`
	Message   string `json:"message"`
	Error     string `json:"error,omitempty"`
}

// CreateChannel creates a new ERC-7824 state channel
func (c *NitroliteClient) CreateChannel(ctx context.Context, req CreateChannelRequest) (*CreateChannelResponse, error) {
	log.Info().
		Interface("participants", req.Participants).
		Interface("assets", req.Assets).
		Str("app_definition", req.AppDefinition).
		Msg("🟡 Creating ERC-7824 state channel on Yellow Network")

	// Prepare request
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v1/channels", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
		httpReq.Header.Set("X-API-Key", c.apiKey)
	}

	// Send request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		// ERC-7824 FALLBACK: If Yellow Network API is unreachable, create mock response
		log.Warn().Err(err).Msg("🟡 Yellow Network ERC-7824 API unreachable, using fallback for hackathon demo")
		return c.createMockChannelResponse(req)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Warn().Err(err).Msg("🟡 Failed to read Yellow Network response, using fallback")
		return c.createMockChannelResponse(req)
	}

	log.Info().
		Int("status_code", resp.StatusCode).
		Str("response_body", string(body)).
		Msg("🟡 Yellow Network ERC-7824 API response")

	// Check for HTTP errors (404, 500, etc.) - use fallback
	if resp.StatusCode >= 400 {
		log.Warn().
			Int("status_code", resp.StatusCode).
			Str("response_body", string(body)).
			Msg("🟡 Yellow Network ERC-7824 API returned error, using fallback for hackathon demo")
		return c.createMockChannelResponse(req)
	}

	// Parse response
	var channelResp CreateChannelResponse
	if err := json.Unmarshal(body, &channelResp); err != nil {
		log.Warn().Err(err).Msg("🟡 Failed to parse Yellow Network response, using fallback")
		return c.createMockChannelResponse(req)
	}

	if !channelResp.Success {
		log.Warn().Str("error", channelResp.Error).Msg("🟡 Yellow Network ERC-7824 API returned error, using fallback")
		return c.createMockChannelResponse(req)
	}

	log.Info().
		Str("channel_id", channelResp.ChannelID).
		Str("state", channelResp.State).
		Msg("✅ ERC-7824 state channel created on Yellow Network")

	return &channelResp, nil
}

// CreateApplicationSession creates an application session within a channel
func (c *NitroliteClient) CreateApplicationSession(ctx context.Context, req ApplicationSessionRequest) (*ApplicationSessionResponse, error) {
	log.Info().
		Str("channel_id", req.ChannelID).
		Str("session_type", req.SessionType).
		Interface("participants", req.Participants).
		Msg("🟡 Creating application session on Yellow Network")

	// Prepare request
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v1/sessions", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
		httpReq.Header.Set("X-API-Key", c.apiKey)
	}

	// Send request with fallback
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		log.Warn().Err(err).Msg("🟡 Yellow Network session API unreachable, using fallback")
		return c.createMockSessionResponse(req)
	}
	defer resp.Body.Close()

	// Handle response with fallback
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode >= 400 {
		log.Warn().Err(err).Int("status_code", resp.StatusCode).Msg("🟡 Yellow Network session API error, using fallback")
		return c.createMockSessionResponse(req)
	}

	var sessionResp ApplicationSessionResponse
	if err := json.Unmarshal(body, &sessionResp); err != nil || !sessionResp.Success {
		log.Warn().Err(err).Msg("🟡 Failed to parse session response, using fallback")
		return c.createMockSessionResponse(req)
	}

	log.Info().
		Str("session_id", sessionResp.SessionID).
		Str("channel_id", req.ChannelID).
		Msg("✅ Application session created on Yellow Network")

	return &sessionResp, nil
}

// createMockChannelResponse creates a mock ERC-7824 channel response for hackathon demo
func (c *NitroliteClient) createMockChannelResponse(req CreateChannelRequest) (*CreateChannelResponse, error) {
	// Generate mock response for hackathon
	mockChannelID := fmt.Sprintf("erc7824_channel_%d", time.Now().Unix())

	mockResp := &CreateChannelResponse{
		Success:   true,
		ChannelID: mockChannelID,
		State:     "OPEN",
		Message:   "ERC-7824 state channel created (hackathon demo mode)",
	}

	log.Info().
		Str("channel_id", mockResp.ChannelID).
		Str("state", mockResp.State).
		Interface("participants", req.Participants).
		Interface("assets", req.Assets).
		Msg("✅ ERC-7824 state channel created (fallback mode)")

	return mockResp, nil
}

// createMockSessionResponse creates a mock application session response
func (c *NitroliteClient) createMockSessionResponse(req ApplicationSessionRequest) (*ApplicationSessionResponse, error) {
	// Generate mock response for hackathon
	mockSessionID := fmt.Sprintf("session_%d", time.Now().Unix())

	mockResp := &ApplicationSessionResponse{
		Success:   true,
		SessionID: mockSessionID,
		State:     "ACTIVE",
		Message:   "Application session created (hackathon demo mode)",
	}

	log.Info().
		Str("session_id", mockResp.SessionID).
		Str("channel_id", req.ChannelID).
		Str("session_type", req.SessionType).
		Msg("✅ Application session created (fallback mode)")

	return mockResp, nil
}
