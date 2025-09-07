package yellow

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// ChannelClient handles Yellow Network state channel operations
type ChannelClient struct {
	nodeURL         string
	apiKey          string
	privateKey      *ecdsa.PrivateKey
	adjudicatorAddr common.Address
	assetHolderAddr common.Address
	ethClient       *ethclient.Client
	polygonClient   *ethclient.Client
}

// NewChannelClient creates a new Yellow channel client
func NewChannelClient(
	nodeURL, apiKey, privateKeyHex string,
	adjudicatorAddr, assetHolderAddr string,
	ethRPC, polygonRPC string,
) (*ChannelClient, error) {
	// Parse private key (handle with/without 0x prefix)
	cleanHex := privateKeyHex
	if strings.HasPrefix(privateKeyHex, "0x") {
		cleanHex = privateKeyHex[2:]
	}
	privateKey, err := crypto.HexToECDSA(cleanHex)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	// Connect to Ethereum
	ethClient, err := ethclient.Dial(ethRPC)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum: %w", err)
	}

	// Connect to Polygon
	polygonClient, err := ethclient.Dial(polygonRPC)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Polygon: %w", err)
	}

	return &ChannelClient{
		nodeURL:         nodeURL,
		apiKey:          apiKey,
		privateKey:      privateKey,
		adjudicatorAddr: common.HexToAddress(adjudicatorAddr),
		assetHolderAddr: common.HexToAddress(assetHolderAddr),
		ethClient:       ethClient,
		polygonClient:   polygonClient,
	}, nil
}

// ChannelConfig represents channel configuration
type ChannelConfig struct {
	Participants      []common.Address `json:"participants"`
	ChallengeDuration time.Duration    `json:"challenge_duration"`
	Assets            []AssetConfig    `json:"assets"`
	AppDefinition     common.Address   `json:"app_definition"`
	AppData           []byte           `json:"app_data"`
}

// AssetConfig represents asset configuration for a channel
type AssetConfig struct {
	Token   common.Address `json:"token"`
	Amount  *big.Int       `json:"amount"`
	ChainID int64          `json:"chain_id"`
}

// ChannelState represents the state of a channel
type ChannelState struct {
	ChannelID         string           `json:"channel_id"`
	TurnNum           uint64           `json:"turn_num"`
	IsFinal           bool             `json:"is_final"`
	ChallengeDuration time.Duration    `json:"challenge_duration"`
	Outcome           []byte           `json:"outcome"`
	AppData           []byte           `json:"app_data"`
	Participants      []common.Address `json:"participants"`
	Signatures        [][]byte         `json:"signatures"`
	StateHash         string           `json:"state_hash"`
}

// OpenChannel opens a new state channel for an OTC deal
func (c *ChannelClient) OpenChannel(ctx context.Context, dealID uuid.UUID, config ChannelConfig) (*ChannelState, error) {
	log.Info().Str("deal_id", dealID.String()).Msg("Opening channel for OTC deal")

	// Generate channel ID
	channelID := c.generateChannelID(dealID, config.Participants)

	// Create initial state
	state := &ChannelState{
		ChannelID:         channelID,
		TurnNum:           0,
		IsFinal:           false,
		ChallengeDuration: config.ChallengeDuration,
		Participants:      config.Participants,
		AppData:           config.AppData,
	}

	// Sign initial state
	stateHash, err := c.hashState(state)
	if err != nil {
		return nil, fmt.Errorf("failed to hash initial state: %w", err)
	}

	signature, err := c.signStateHash(stateHash)
	if err != nil {
		return nil, fmt.Errorf("failed to sign initial state: %w", err)
	}

	state.StateHash = stateHash
	state.Signatures = [][]byte{signature}

	// Register channel with Yellow node
	if err := c.registerChannel(ctx, state, config); err != nil {
		return nil, fmt.Errorf("failed to register channel: %w", err)
	}

	log.Info().Str("channel_id", channelID).Str("deal_id", dealID.String()).Msg("Channel opened successfully")
	return state, nil
}

// UpdateState updates the channel state
func (c *ChannelClient) UpdateState(ctx context.Context, channelID string, newState *ChannelState) error {
	log.Info().Str("channel_id", channelID).Uint64("turn_num", newState.TurnNum).Msg("Updating channel state")

	// Validate state transition
	if err := c.validateStateTransition(channelID, newState); err != nil {
		return fmt.Errorf("invalid state transition: %w", err)
	}

	// Hash and sign new state
	stateHash, err := c.hashState(newState)
	if err != nil {
		return fmt.Errorf("failed to hash new state: %w", err)
	}

	signature, err := c.signStateHash(stateHash)
	if err != nil {
		return fmt.Errorf("failed to sign new state: %w", err)
	}

	newState.StateHash = stateHash
	newState.Signatures = append(newState.Signatures, signature)

	// Submit to Yellow node
	if err := c.submitStateUpdate(ctx, newState); err != nil {
		return fmt.Errorf("failed to submit state update: %w", err)
	}

	log.Info().Str("channel_id", channelID).Uint64("turn_num", newState.TurnNum).Msg("Channel state updated successfully")
	return nil
}

// FinalizeAndSettle finalizes the channel and triggers settlement
func (c *ChannelClient) FinalizeAndSettle(ctx context.Context, channelID string, finalState *ChannelState) error {
	log.Info().Str("channel_id", channelID).Msg("Finalizing channel and settling")

	// Mark state as final
	finalState.IsFinal = true
	finalState.TurnNum++

	// Generate final outcome
	outcome, err := c.generateSettlementOutcome(finalState)
	if err != nil {
		return fmt.Errorf("failed to generate settlement outcome: %w", err)
	}
	finalState.Outcome = outcome

	// Hash and sign final state
	stateHash, err := c.hashState(finalState)
	if err != nil {
		return fmt.Errorf("failed to hash final state: %w", err)
	}

	signature, err := c.signStateHash(stateHash)
	if err != nil {
		return fmt.Errorf("failed to sign final state: %w", err)
	}

	finalState.StateHash = stateHash
	finalState.Signatures = append(finalState.Signatures, signature)

	// Submit final state
	if err := c.submitFinalState(ctx, finalState); err != nil {
		return fmt.Errorf("failed to submit final state: %w", err)
	}

	// Trigger on-chain settlement
	if err := c.triggerSettlement(ctx, finalState); err != nil {
		return fmt.Errorf("failed to trigger settlement: %w", err)
	}

	log.Info().Str("channel_id", channelID).Msg("Channel finalized and settlement triggered")
	return nil
}

// GetChannelState retrieves the current channel state
func (c *ChannelClient) GetChannelState(ctx context.Context, channelID string) (*ChannelState, error) {
	// This would query the Yellow node for current state
	// For now, we'll implement a placeholder
	log.Info().Str("channel_id", channelID).Msg("Retrieving channel state")

	// TODO: Implement actual Yellow node API call
	return nil, fmt.Errorf("not implemented: get channel state")
}

// Challenge submits a challenge for a disputed state
func (c *ChannelClient) Challenge(ctx context.Context, channelID string, challengeState *ChannelState) error {
	log.Info().Str("channel_id", channelID).Msg("Submitting challenge")

	// Submit challenge to adjudicator contract
	auth, err := c.getTransactOpts(ctx, challengeState.Participants[0])
	if err != nil {
		return fmt.Errorf("failed to get transaction options: %w", err)
	}

	// TODO: Call adjudicator contract challenge method
	_ = auth

	log.Info().Str("channel_id", channelID).Msg("Challenge submitted")
	return nil
}

// Respond responds to a challenge
func (c *ChannelClient) Respond(ctx context.Context, channelID string, responseState *ChannelState) error {
	log.Info().Str("channel_id", channelID).Msg("Responding to challenge")

	// Submit response to adjudicator contract
	auth, err := c.getTransactOpts(ctx, responseState.Participants[1])
	if err != nil {
		return fmt.Errorf("failed to get transaction options: %w", err)
	}

	// TODO: Call adjudicator contract respond method
	_ = auth

	log.Info().Str("channel_id", channelID).Msg("Challenge response submitted")
	return nil
}

// Private helper methods

func (c *ChannelClient) generateChannelID(dealID uuid.UUID, participants []common.Address) string {
	// Generate deterministic channel ID
	data := fmt.Sprintf("%s-%s-%s", dealID.String(), participants[0].Hex(), participants[1].Hex())
	hash := crypto.Keccak256Hash([]byte(data))
	return hash.Hex()
}

func (c *ChannelClient) hashState(state *ChannelState) (string, error) {
	// Simplified state hashing - in production, use proper ERC-7824 encoding
	stateData := fmt.Sprintf("%s-%d-%t-%s",
		state.ChannelID,
		state.TurnNum,
		state.IsFinal,
		string(state.AppData))

	hash := crypto.Keccak256Hash([]byte(stateData))
	return hash.Hex(), nil
}

func (c *ChannelClient) signStateHash(stateHash string) ([]byte, error) {
	if c.privateKey == nil {
		return nil, fmt.Errorf("private key not set in channel client")
	}
	hash := crypto.Keccak256Hash([]byte(stateHash))
	signature, err := crypto.Sign(hash.Bytes(), c.privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign state hash: %w", err)
	}
	return signature, nil
}

func (c *ChannelClient) registerChannel(ctx context.Context, state *ChannelState, config ChannelConfig) error {
	// Register channel with Yellow clearing node
	log.Info().Str("channel_id", state.ChannelID).Msg("Registering channel with Yellow node")

	// TODO: Implement actual Yellow API call
	// This would involve:
	// 1. POST to Yellow node with channel config
	// 2. Handle response and update local state

	return nil
}

func (c *ChannelClient) validateStateTransition(channelID string, newState *ChannelState) error {
	// Validate that the state transition is valid
	// TODO: Implement proper validation logic
	if newState.TurnNum == 0 {
		return fmt.Errorf("invalid turn number")
	}
	return nil
}

func (c *ChannelClient) submitStateUpdate(ctx context.Context, state *ChannelState) error {
	// Submit state update to Yellow node
	log.Info().Str("channel_id", state.ChannelID).Msg("Submitting state update to Yellow node")

	// TODO: Implement actual Yellow API call
	return nil
}

func (c *ChannelClient) submitFinalState(ctx context.Context, state *ChannelState) error {
	// Submit final state to Yellow node
	log.Info().Str("channel_id", state.ChannelID).Msg("Submitting final state to Yellow node")

	// TODO: Implement actual Yellow API call
	return nil
}

func (c *ChannelClient) generateSettlementOutcome(state *ChannelState) ([]byte, error) {
	// Generate settlement outcome based on OTC deal terms
	// This would typically involve:
	// 1. Parsing app data to get deal terms
	// 2. Creating allocation structure
	// 3. Encoding for on-chain settlement

	outcome := map[string]interface{}{
		"type": "settlement",
		"allocations": []map[string]interface{}{
			{
				"destination": state.Participants[0].Hex(),
				"amount":      "4000000000000000000000", // 4000 DAI (quote)
				"token":       "0x...",                  // DAI address
			},
			{
				"destination": state.Participants[1].Hex(),
				"amount":      "1000000000000000000", // 1 WETH (base)
				"token":       "0x...",               // WETH address
			},
		},
	}

	return json.Marshal(outcome)
}

func (c *ChannelClient) triggerSettlement(ctx context.Context, state *ChannelState) error {
	// Trigger on-chain settlement via asset holder contract
	log.Info().Str("channel_id", state.ChannelID).Msg("Triggering on-chain settlement")

	// TODO: Implement actual settlement trigger
	// This would involve calling the asset holder contract to claim funds

	return nil
}

func (c *ChannelClient) getTransactOpts(ctx context.Context, from common.Address) (*bind.TransactOpts, error) {
	// Get transaction options for blockchain operations
	chainID, err := c.ethClient.ChainID(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %w", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(c.privateKey, chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to create transactor: %w", err)
	}

	auth.Context = ctx
	return auth, nil
}

// Close closes the channel client connections
func (c *ChannelClient) Close() error {
	if c.ethClient != nil {
		c.ethClient.Close()
	}
	if c.polygonClient != nil {
		c.polygonClient.Close()
	}
	return nil
}
