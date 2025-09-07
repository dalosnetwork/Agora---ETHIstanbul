package yellow

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

// WebSocketNitroliteClient handles ERC-7824 state channel operations via WebSocket RPC
// Based on the official ERC-7824 Nitrolite RPC specification: https://erc7824.org/nitrolite_rpc/message_creation_api
type WebSocketNitroliteClient struct {
	endpoint   string
	privateKey *ecdsa.PrivateKey
	address    string
	conn       *websocket.Conn
	requestID  int64
}

// NewWebSocketNitroliteClient creates a new Nitrolite WebSocket client
func NewWebSocketNitroliteClient(endpoint, privateKeyHex string) (*WebSocketNitroliteClient, error) {
	// Remove 0x prefix if present
	if len(privateKeyHex) > 2 && privateKeyHex[:2] == "0x" {
		privateKeyHex = privateKeyHex[2:]
	}

	// Parse private key
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}

	// Derive address
	address := crypto.PubkeyToAddress(privateKey.PublicKey).Hex()

	return &WebSocketNitroliteClient{
		endpoint:   endpoint,
		privateKey: privateKey,
		address:    address,
		requestID:  1,
	}, nil
}

// Connect establishes WebSocket connection to Nitrolite broker
func (c *WebSocketNitroliteClient) Connect(ctx context.Context) error {
	u, err := url.Parse(c.endpoint)
	if err != nil {
		return fmt.Errorf("invalid endpoint URL: %w", err)
	}

	log.Info().
		Str("endpoint", c.endpoint).
		Str("address", c.address).
		Msg("🔗 Connecting to Nitrolite broker via WebSocket")

	conn, _, err := websocket.DefaultDialer.DialContext(ctx, u.String(), nil)
	if err != nil {
		return fmt.Errorf("failed to connect to Nitrolite broker: %w", err)
	}

	c.conn = conn
	log.Info().Msg("✅ Connected to Nitrolite broker")
	return nil
}

// Disconnect closes WebSocket connection
func (c *WebSocketNitroliteClient) Disconnect() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// AuthenticateWithBroker performs the full authentication flow
// Based on: https://erc7824.org/nitrolite_rpc/message_creation_api#authentication
func (c *WebSocketNitroliteClient) AuthenticateWithBroker(ctx context.Context) error {
	log.Info().
		Str("address", c.address).
		Msg("🔐 Starting authentication with Nitrolite broker")

	// Step 1: Send auth_request
	authRequest := c.createAuthRequestMessage()
	if err := c.sendMessage(authRequest); err != nil {
		return fmt.Errorf("failed to send auth request: %w", err)
	}

	// Step 2: Wait for auth_challenge
	challenge, err := c.waitForAuthChallenge(ctx)
	if err != nil {
		return fmt.Errorf("failed to receive auth challenge: %w", err)
	}

	// Step 3: Send auth_verify with signed challenge
	authVerify, err := c.createAuthVerifyMessage(challenge)
	if err != nil {
		return fmt.Errorf("failed to create auth verify: %w", err)
	}

	if err := c.sendMessage(authVerify); err != nil {
		return fmt.Errorf("failed to send auth verify: %w", err)
	}

	// Step 4: Wait for auth_success
	if err := c.waitForAuthSuccess(ctx); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	log.Info().Msg("✅ Successfully authenticated with Nitrolite broker")
	return nil
}

// CreateAppSession creates a new application session (state channel for OTC trading)
// Based on: https://erc7824.org/nitrolite_rpc/message_creation_api#application-session-management
func (c *WebSocketNitroliteClient) CreateAppSession(ctx context.Context, params CreateAppSessionParams) (*AppSessionResponse, error) {
	log.Info().
		Str("base_token", params.BaseToken).
		Str("quote_token", params.QuoteToken).
		Int64("maker_chain", params.MakerChainID).
		Int64("taker_chain", params.TakerChainID).
		Msg("🏗️ Creating application session for OTC deal")

	message := c.createAppSessionMessage(params)
	if err := c.sendMessage(message); err != nil {
		return nil, fmt.Errorf("failed to send create app session: %w", err)
	}

	// Wait for response
	response, err := c.waitForAppSessionResponse(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to receive app session response: %w", err)
	}

	log.Info().
		Str("session_id", response.SessionID).
		Str("channel_id", response.ChannelID).
		Msg("✅ Application session created successfully")

	return response, nil
}

// SendApplicationMessage sends a message within an active application session
// Based on: https://erc7824.org/nitrolite_rpc/message_creation_api#application-specific-messaging
func (c *WebSocketNitroliteClient) SendApplicationMessage(ctx context.Context, sessionID string, messageData interface{}) error {
	log.Info().
		Str("session_id", sessionID).
		Msg("📤 Sending application message")

	message := c.createApplicationMessage(sessionID, messageData)
	if err := c.sendMessage(message); err != nil {
		return fmt.Errorf("failed to send application message: %w", err)
	}

	log.Info().Msg("✅ Application message sent successfully")
	return nil
}

// CloseAppSession closes an application session
// Based on: https://erc7824.org/nitrolite_rpc/message_creation_api#application-session-management
func (c *WebSocketNitroliteClient) CloseAppSession(ctx context.Context, sessionID string, finalAllocations map[string]string) error {
	log.Info().
		Str("session_id", sessionID).
		Msg("🔒 Closing application session")

	message := c.createCloseAppSessionMessage(sessionID, finalAllocations)
	if err := c.sendMessage(message); err != nil {
		return fmt.Errorf("failed to send close app session: %w", err)
	}

	log.Info().Msg("✅ Application session closed successfully")
	return nil
}

// Helper methods for message creation (based on ERC-7824 spec)

func (c *WebSocketNitroliteClient) createAuthRequestMessage() NitroliteRPCMessage {
	c.requestID++
	return NitroliteRPCMessage{
		JSONRPC: "2.0",
		Method:  "auth_request",
		Params: AuthRequestParams{
			ClientAddress: c.address,
			Timestamp:     time.Now().Unix(),
		},
		ID: c.requestID,
	}
}

func (c *WebSocketNitroliteClient) createAuthVerifyMessage(challenge string) (NitroliteRPCMessage, error) {
	// Sign the challenge using EIP-191 personal message signing
	message := fmt.Sprintf("\x19Ethereum Signed Message:\n%d%s", len(challenge), challenge)
	messageHash := crypto.Keccak256Hash([]byte(message))
	signature, err := crypto.Sign(messageHash.Bytes(), c.privateKey)
	if err != nil {
		return NitroliteRPCMessage{}, fmt.Errorf("failed to sign challenge: %w", err)
	}

	// Adjust recovery ID for Ethereum
	if signature[64] < 27 {
		signature[64] += 27
	}

	c.requestID++
	return NitroliteRPCMessage{
		JSONRPC: "2.0",
		Method:  "auth_verify",
		Params: AuthVerifyParams{
			ClientAddress: c.address,
			Challenge:     challenge,
			Signature:     fmt.Sprintf("0x%x", signature),
			Timestamp:     time.Now().Unix(),
		},
		ID: c.requestID,
	}, nil
}

func (c *WebSocketNitroliteClient) createAppSessionMessage(params CreateAppSessionParams) NitroliteRPCMessage {
	c.requestID++
	return NitroliteRPCMessage{
		JSONRPC: "2.0",
		Method:  "create_app_session",
		Params: []CreateAppSessionRequest{{
			Participants:    []string{c.address, params.CounterpartyAddress},
			AppDefinition:   params.AppDefinition,
			AppData:         params.AppData,
			FundingAmounts:  params.FundingAmounts,
			ChallengePeriod: params.ChallengePeriod,
		}},
		ID: c.requestID,
	}
}

func (c *WebSocketNitroliteClient) createApplicationMessage(sessionID string, messageData interface{}) NitroliteRPCMessage {
	c.requestID++
	return NitroliteRPCMessage{
		JSONRPC: "2.0",
		Method:  "message",
		Params: ApplicationMessageParams{
			AppSessionID: sessionID,
			MessageData:  messageData,
			Timestamp:    time.Now().Unix(),
		},
		ID: c.requestID,
	}
}

func (c *WebSocketNitroliteClient) createCloseAppSessionMessage(sessionID string, finalAllocations map[string]string) NitroliteRPCMessage {
	c.requestID++
	return NitroliteRPCMessage{
		JSONRPC: "2.0",
		Method:  "close_app_session",
		Params: []CloseAppSessionRequest{{
			AppSessionID:     sessionID,
			FinalAllocations: finalAllocations,
		}},
		ID: c.requestID,
	}
}

// Helper methods for receiving messages

func (c *WebSocketNitroliteClient) sendMessage(message NitroliteRPCMessage) error {
	if c.conn == nil {
		return fmt.Errorf("not connected to broker")
	}

	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	log.Debug().
		Str("method", message.Method).
		Int64("id", message.ID).
		RawJSON("message", data).
		Msg("📤 Sending RPC message to Nitrolite broker")

	return c.conn.WriteMessage(websocket.TextMessage, data)
}

func (c *WebSocketNitroliteClient) waitForAuthChallenge(ctx context.Context) (string, error) {
	timeout := time.NewTimer(30 * time.Second)
	defer timeout.Stop()

	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-timeout.C:
			return "", fmt.Errorf("timeout waiting for auth challenge")
		default:
			var response NitroliteRPCResponse
			if err := c.conn.ReadJSON(&response); err != nil {
				return "", fmt.Errorf("failed to read response: %w", err)
			}

			log.Debug().
				Str("method", response.Method).
				Interface("params", response.Params).
				Msg("📥 Received response from Nitrolite broker")

			if response.Method == "auth_challenge" {
				if params, ok := response.Params.(map[string]interface{}); ok {
					if challenge, ok := params["challenge"].(string); ok {
						log.Info().Str("challenge", challenge[:20]+"...").Msg("🔐 Received auth challenge")
						return challenge, nil
					}
				}
				return "", fmt.Errorf("invalid auth challenge format")
			}
		}
	}
}

func (c *WebSocketNitroliteClient) waitForAuthSuccess(ctx context.Context) error {
	timeout := time.NewTimer(30 * time.Second)
	defer timeout.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timeout.C:
			return fmt.Errorf("timeout waiting for auth success")
		default:
			var response NitroliteRPCResponse
			if err := c.conn.ReadJSON(&response); err != nil {
				return fmt.Errorf("failed to read response: %w", err)
			}

			log.Debug().
				Str("method", response.Method).
				Interface("params", response.Params).
				Msg("📥 Received auth response from Nitrolite broker")

			if response.Method == "auth_success" {
				log.Info().Msg("✅ Authentication successful")
				return nil
			}
			if response.Method == "auth_failure" {
				log.Error().Interface("params", response.Params).Msg("❌ Authentication failed")
				return fmt.Errorf("authentication failed: %v", response.Params)
			}
		}
	}
}

func (c *WebSocketNitroliteClient) waitForAppSessionResponse(ctx context.Context) (*AppSessionResponse, error) {
	timeout := time.NewTimer(60 * time.Second)
	defer timeout.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timeout.C:
			return nil, fmt.Errorf("timeout waiting for app session response")
		default:
			var response NitroliteRPCResponse
			if err := c.conn.ReadJSON(&response); err != nil {
				return nil, fmt.Errorf("failed to read response: %w", err)
			}

			log.Debug().
				Str("method", response.Method).
				Interface("params", response.Params).
				Msg("📥 Received app session response from Nitrolite broker")

			if response.Method == "app_session_created" || response.Method == "create_app_session_response" {
				var appResponse AppSessionResponse
				data, _ := json.Marshal(response.Params)
				if err := json.Unmarshal(data, &appResponse); err != nil {
					return nil, fmt.Errorf("failed to parse app session response: %w", err)
				}
				return &appResponse, nil
			}

			if response.Error != nil {
				return nil, fmt.Errorf("app session creation failed: %v", response.Error)
			}
		}
	}
}

// Types based on ERC-7824 Nitrolite RPC specification

type NitroliteRPCMessage struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params"`
	ID      int64       `json:"id"`
}

type NitroliteRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method,omitempty"`
	Params  interface{} `json:"params,omitempty"`
	Result  interface{} `json:"result,omitempty"`
	Error   interface{} `json:"error,omitempty"`
	ID      int64       `json:"id"`
}

type AuthRequestParams struct {
	ClientAddress string `json:"client_address"`
	Timestamp     int64  `json:"timestamp"`
}

type AuthVerifyParams struct {
	ClientAddress string `json:"client_address"`
	Challenge     string `json:"challenge"`
	Signature     string `json:"signature"`
	Timestamp     int64  `json:"timestamp"`
}

type CreateAppSessionParams struct {
	CounterpartyAddress string            `json:"counterparty_address"`
	BaseToken           string            `json:"base_token"`
	QuoteToken          string            `json:"quote_token"`
	MakerChainID        int64             `json:"maker_chain_id"`
	TakerChainID        int64             `json:"taker_chain_id"`
	AppDefinition       string            `json:"app_definition"`
	AppData             interface{}       `json:"app_data"`
	FundingAmounts      map[string]string `json:"funding_amounts"`
	ChallengePeriod     int64             `json:"challenge_period"`
}

type CreateAppSessionRequest struct {
	Participants    []string          `json:"participants"`
	AppDefinition   string            `json:"app_definition"`
	AppData         interface{}       `json:"app_data"`
	FundingAmounts  map[string]string `json:"funding_amounts"`
	ChallengePeriod int64             `json:"challenge_period"`
}

type CloseAppSessionRequest struct {
	AppSessionID     string            `json:"app_session_id"`
	FinalAllocations map[string]string `json:"final_allocations"`
}

type ApplicationMessageParams struct {
	AppSessionID string      `json:"app_session_id"`
	MessageData  interface{} `json:"message_data"`
	Timestamp    int64       `json:"timestamp"`
}

type AppSessionResponse struct {
	SessionID string `json:"session_id"`
	ChannelID string `json:"channel_id"`
	Status    string `json:"status"`
}
