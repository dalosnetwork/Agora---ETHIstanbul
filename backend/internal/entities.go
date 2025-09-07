package internal

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Deal represents an OTC trading deal
type Deal struct {
	ID           uuid.UUID   `json:"id" db:"id"`
	IdNumeric    *int64      `json:"id_numeric,omitempty" db:"id_numeric"` // On-chain numeric deal ID
	Maker        string      `json:"maker" db:"maker"`
	BaseToken    string      `json:"base_token" db:"base_token"`
	BaseAmount   string      `json:"base_amount" db:"base_amount"`
	QuoteToken   string      `json:"quote_token" db:"quote_token"`
	QuoteAmount  string      `json:"quote_amount" db:"quote_amount"`
	MakerChainID int64       `json:"maker_chain_id" db:"maker_chain_id"`
	TakerChainID int64       `json:"taker_chain_id" db:"taker_chain_id"`
	Visibility   Visibility  `json:"visibility" db:"visibility"`
	Whitelist    StringArray `json:"whitelist" db:"whitelist"`
	Expiry       time.Time   `json:"expiry" db:"expiry"`
	Nonce        int64       `json:"nonce" db:"nonce"`
	Status       DealStatus  `json:"status" db:"status"`
	Taker        *string     `json:"taker,omitempty" db:"taker"`
	CreatedAt    time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at" db:"updated_at"`
	FilledAt     *time.Time  `json:"filled_at,omitempty" db:"filled_at"`
	SettledAt    *time.Time  `json:"settled_at,omitempty" db:"settled_at"`
	TxHash       *string     `json:"tx_hash,omitempty" db:"tx_hash"`
	BlockNumber  *int64      `json:"block_number,omitempty" db:"block_number"`
}

// DealStatus represents the status of a deal
type DealStatus string

const (
	DealStatusPending  DealStatus = "PENDING"
	DealStatusFilled   DealStatus = "FILLED"
	DealStatusSettled  DealStatus = "SETTLED"
	DealStatusCanceled DealStatus = "CANCELED"
	DealStatusExpired  DealStatus = "EXPIRED"
)

// Visibility represents deal visibility
type Visibility string

const (
	VisibilityPublic  Visibility = "PUBLIC"
	VisibilityPrivate Visibility = "PRIVATE"
)

// Settlement represents a settlement record
type Settlement struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	DealID      uuid.UUID  `json:"deal_id" db:"deal_id"`
	ChannelID   *string    `json:"channel_id,omitempty" db:"channel_id"`
	Maker       string     `json:"maker" db:"maker"`
	Taker       string     `json:"taker" db:"taker"`
	BaseAmount  string     `json:"base_amount" db:"base_amount"`
	QuoteAmount string     `json:"quote_amount" db:"quote_amount"`
	FeeAmount   string     `json:"fee_amount" db:"fee_amount"`
	FeeVault    string     `json:"fee_vault" db:"fee_vault"`
	Status      string     `json:"status" db:"status"`
	Proof       *string    `json:"proof,omitempty" db:"proof"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	SettledAt   *time.Time `json:"settled_at,omitempty" db:"settled_at"`
	TxHash      *string    `json:"tx_hash,omitempty" db:"tx_hash"`
	ErrorMsg    *string    `json:"error_msg,omitempty" db:"error_msg"`
}

// ChannelState represents a state channel state
type ChannelState struct {
	ID                uuid.UUID   `json:"id" db:"id"`
	ChannelID         string      `json:"channel_id" db:"channel_id"`
	DealID            uuid.UUID   `json:"deal_id" db:"deal_id"`
	TurnNum           int64       `json:"turn_num" db:"turn_num"`
	IsFinal           bool        `json:"is_final" db:"is_final"`
	ChallengeDuration int64       `json:"challenge_duration" db:"challenge_duration"`
	Outcome           *string     `json:"outcome,omitempty" db:"outcome"`
	AppData           *string     `json:"app_data,omitempty" db:"app_data"`
	Participants      StringArray `json:"participants" db:"participants"`
	Signatures        StringArray `json:"signatures,omitempty" db:"signatures"`
	StateHash         string      `json:"state_hash" db:"state_hash"`
	CreatedAt         time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at" db:"updated_at"`
}

// ChainInfo represents blockchain information
type ChainInfo struct {
	ID              int64     `json:"id" db:"id"`
	Name            string    `json:"name" db:"name"`
	ChainID         int64     `json:"chain_id" db:"chain_id"`
	RPCURL          string    `json:"rpc_url" db:"rpc_url"`
	ContractAddress string    `json:"contract_address" db:"contract_address"`
	IsActive        bool      `json:"is_active" db:"is_active"`
	BlockTime       int64     `json:"block_time" db:"block_time"`
	LastBlock       *int64    `json:"last_block,omitempty" db:"last_block"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// EventLog represents blockchain event logs
type EventLog struct {
	ID          uuid.UUID   `json:"id" db:"id"`
	ChainID     int64       `json:"chain_id" db:"chain_id"`
	Address     string      `json:"address" db:"address"`
	Topics      StringArray `json:"topics" db:"topics"`
	Data        string      `json:"data" db:"data"`
	BlockNumber int64       `json:"block_number" db:"block_number"`
	TxHash      string      `json:"tx_hash" db:"tx_hash"`
	TxIndex     int64       `json:"tx_index" db:"tx_index"`
	LogIndex    int64       `json:"log_index" db:"log_index"`
	EventName   string      `json:"event_name" db:"event_name"`
	DealID      *uuid.UUID  `json:"deal_id,omitempty" db:"deal_id"`
	ProcessedAt *time.Time  `json:"processed_at,omitempty" db:"processed_at"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
}

// AuditLog represents audit trail
type AuditLog struct {
	ID        uuid.UUID `json:"id" db:"id"`
	UserAddr  string    `json:"user_addr" db:"user_addr"`
	Action    string    `json:"action" db:"action"`
	Resource  string    `json:"resource" db:"resource"`
	Details   JSONMap   `json:"details" db:"details"`
	IPAddress string    `json:"ip_address" db:"ip_address"`
	UserAgent string    `json:"user_agent" db:"user_agent"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// CreateDealRequest represents the request to create a deal
type CreateDealRequest struct {
	BaseToken    string     `json:"base_token" binding:"required"`
	BaseAmount   string     `json:"base_amount" binding:"required"`
	QuoteToken   string     `json:"quote_token" binding:"required"`
	QuoteAmount  string     `json:"quote_amount" binding:"required"`
	MakerChainID int64      `json:"maker_chain_id" binding:"required"`
	TakerChainID int64      `json:"taker_chain_id" binding:"required"`
	Visibility   Visibility `json:"visibility" binding:"required,oneof=PUBLIC PRIVATE"`
	Whitelist    []string   `json:"whitelist,omitempty"`
	ExpiryHours  int        `json:"expiry_hours" binding:"required,min=1,max=720"` // 1 hour to 30 days
}

// FillDealRequest represents the request to fill a deal
type FillDealRequest struct {
	TakerAddress string `json:"taker_address" binding:"required"`
	QuoteProof   string `json:"quote_proof,omitempty"`
}

// StringArray is a custom type for handling string arrays in PostgreSQL
type StringArray []string

// Scan implements the sql.Scanner interface
func (a *StringArray) Scan(value interface{}) error {
	if value == nil {
		*a = nil
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, a)
	case string:
		return json.Unmarshal([]byte(v), a)
	default:
		return fmt.Errorf("cannot scan %T into StringArray", value)
	}
}

// Value implements the driver.Valuer interface
func (a StringArray) Value() (driver.Value, error) {
	if a == nil {
		return nil, nil
	}
	return json.Marshal(a)
}

// JSONMap is a custom type for handling JSON maps in PostgreSQL
type JSONMap map[string]interface{}

// Scan implements the sql.Scanner interface
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, j)
	case string:
		return json.Unmarshal([]byte(v), j)
	default:
		return fmt.Errorf("cannot scan %T into JSONMap", value)
	}
}

// Value implements the driver.Valuer interface
func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// API Response types
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

type Meta struct {
	Page       int `json:"page,omitempty"`
	Limit      int `json:"limit,omitempty"`
	Total      int `json:"total,omitempty"`
	TotalPages int `json:"total_pages,omitempty"`
}

// Health check response
type HealthResponse struct {
	Status      string            `json:"status"`
	Version     string            `json:"version"`
	Environment string            `json:"environment"`
	Timestamp   time.Time         `json:"timestamp"`
	Services    map[string]string `json:"services"`
}

// Settlement request/response types
type SettlementRequest struct {
	DealID     uuid.UUID `json:"deal_id" binding:"required"`
	Proof      string    `json:"proof,omitempty"`
	Signatures []string  `json:"signatures,omitempty"`
}

type SettlementResponse struct {
	SettlementID uuid.UUID `json:"settlement_id"`
	Status       string    `json:"status"`
	ChannelID    string    `json:"channel_id,omitempty"`
	TxHash       string    `json:"tx_hash,omitempty"`
}

// Channel management types
type ChannelOpenRequest struct {
	DealID       uuid.UUID `json:"deal_id" binding:"required"`
	Participants []string  `json:"participants" binding:"required,min=2,max=2"`
	Assets       []Asset   `json:"assets" binding:"required"`
}

type Asset struct {
	Token   string `json:"token" binding:"required"`
	Amount  string `json:"amount" binding:"required"`
	ChainID int64  `json:"chain_id" binding:"required"`
}

type ChannelOpenResponse struct {
	ChannelID string `json:"channel_id"`
	Status    string `json:"status"`
}
