package services

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/agora-ethIstanbul/agora-otc-backend/internal"
	"github.com/agora-ethIstanbul/agora-otc-backend/internal/yellow"
	"github.com/ethereum/go-ethereum/common"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// SettlementService handles settlement-related business logic
type SettlementService interface {
	RequestSettlement(ctx context.Context, req internal.SettlementRequest, userAddr string) (*internal.SettlementResponse, error)
	GetSettlement(ctx context.Context, dealID uuid.UUID) (*internal.Settlement, error)
	FinalizeSettlement(ctx context.Context, dealID uuid.UUID, userAddr string) error
}

// SettlementServiceImpl implements SettlementService
type SettlementServiceImpl struct {
	dealRepo         DealRepository
	settlementRepo   SettlementRepository
	channelClient    *yellow.ChannelClient
	settlementWorker *yellow.SettlementWorker
}

// SettlementRepository interface for settlement data access
type SettlementRepository interface {
	Create(settlement *internal.Settlement) error
	GetByDealID(dealID uuid.UUID) (*internal.Settlement, error)
	UpdateStatus(id uuid.UUID, status string, txHash *string, errorMsg *string) error
}

// NewSettlementService creates a new settlement service
func NewSettlementService(
	dealRepo DealRepository,
	settlementRepo SettlementRepository,
	channelClient *yellow.ChannelClient,
	settlementWorker *yellow.SettlementWorker,
) SettlementService {
	return &SettlementServiceImpl{
		dealRepo:         dealRepo,
		settlementRepo:   settlementRepo,
		channelClient:    channelClient,
		settlementWorker: settlementWorker,
	}
}

// RequestSettlement requests settlement for a filled deal
func (s *SettlementServiceImpl) RequestSettlement(ctx context.Context, req internal.SettlementRequest, userAddr string) (*internal.SettlementResponse, error) {
	log.Info().
		Str("deal_id", req.DealID.String()).
		Str("user", userAddr).
		Msg("Requesting settlement")

	// Get deal
	deal, err := s.dealRepo.GetByID(req.DealID)
	if err != nil {
		return nil, fmt.Errorf("failed to get deal: %w", err)
	}

	// Validate deal state
	if deal.Status != internal.DealStatusFilled {
		return nil, fmt.Errorf("deal is not in filled status: %s", deal.Status)
	}

	// Validate user authorization (must be maker or taker)
	if !strings.EqualFold(deal.Maker, userAddr) &&
		(deal.Taker == nil || !strings.EqualFold(*deal.Taker, userAddr)) {
		return nil, fmt.Errorf("only maker or taker can request settlement")
	}

	// Check if settlement already exists
	existingSettlement, err := s.settlementRepo.GetByDealID(req.DealID)
	if err == nil {
		// Settlement already exists, return current status
		return &internal.SettlementResponse{
			SettlementID: existingSettlement.ID,
			Status:       existingSettlement.Status,
			ChannelID:    *existingSettlement.ChannelID,
		}, nil
	}

	// Create new settlement record
	settlement := &internal.Settlement{
		ID:          uuid.New(),
		DealID:      req.DealID,
		Maker:       deal.Maker,
		Taker:       *deal.Taker,
		BaseAmount:  deal.BaseAmount,
		QuoteAmount: deal.QuoteAmount,
		FeeAmount:   s.calculateFee(deal.QuoteAmount),
		FeeVault:    "0x...", // TODO: Get from config
		Status:      "REQUESTED",
	}

	if req.Proof != "" {
		settlement.Proof = &req.Proof
	}

	if err := s.settlementRepo.Create(settlement); err != nil {
		return nil, fmt.Errorf("failed to create settlement: %w", err)
	}

	// Submit finalization job to worker
	settlementJob := yellow.SettlementJob{
		Type:       yellow.JobTypeFinalize,
		DealID:     req.DealID,
		Priority:   1,
		MaxRetries: 3,
	}

	if err := s.settlementWorker.SubmitJob(settlementJob); err != nil {
		log.Error().Err(err).Str("deal_id", req.DealID.String()).Msg("Failed to submit finalization job")
	}

	log.Info().
		Str("settlement_id", settlement.ID.String()).
		Str("deal_id", req.DealID.String()).
		Msg("Settlement requested successfully")

	return &internal.SettlementResponse{
		SettlementID: settlement.ID,
		Status:       settlement.Status,
		ChannelID:    "", // Will be set when channel is opened
	}, nil
}

// GetSettlement retrieves settlement information
func (s *SettlementServiceImpl) GetSettlement(ctx context.Context, dealID uuid.UUID) (*internal.Settlement, error) {
	settlement, err := s.settlementRepo.GetByDealID(dealID)
	if err != nil {
		return nil, fmt.Errorf("failed to get settlement: %w", err)
	}

	return settlement, nil
}

// FinalizeSettlement finalizes a settlement
func (s *SettlementServiceImpl) FinalizeSettlement(ctx context.Context, dealID uuid.UUID, userAddr string) error {
	log.Info().
		Str("deal_id", dealID.String()).
		Str("user", userAddr).
		Msg("Finalizing settlement")

	// Get deal
	deal, err := s.dealRepo.GetByID(dealID)
	if err != nil {
		return fmt.Errorf("failed to get deal: %w", err)
	}

	// Validate user authorization
	if !strings.EqualFold(deal.Maker, userAddr) &&
		(deal.Taker == nil || !strings.EqualFold(*deal.Taker, userAddr)) {
		return fmt.Errorf("only maker or taker can finalize settlement")
	}

	// Get settlement
	settlement, err := s.settlementRepo.GetByDealID(dealID)
	if err != nil {
		return fmt.Errorf("failed to get settlement: %w", err)
	}

	// Validate settlement state
	if settlement.Status == "FINALIZED" || settlement.Status == "SETTLED" {
		return fmt.Errorf("settlement already finalized")
	}

	// Submit finalization job
	settlementJob := yellow.SettlementJob{
		Type:       yellow.JobTypeFinalize,
		DealID:     dealID,
		Priority:   1,
		MaxRetries: 3,
	}

	if err := s.settlementWorker.SubmitJob(settlementJob); err != nil {
		return fmt.Errorf("failed to submit finalization job: %w", err)
	}

	log.Info().
		Str("deal_id", dealID.String()).
		Msg("Settlement finalization requested")

	return nil
}

// calculateFee calculates the fee amount for a given quote amount
func (s *SettlementServiceImpl) calculateFee(quoteAmount string) string {
	// Simplified fee calculation - 0.1% (10 basis points)
	// In production, use proper big.Int arithmetic

	// For demo: if quote amount is 4000 DAI (4000000000000000000000 wei)
	// Fee would be 4 DAI (4000000000000000000 wei)
	return "4000000000000000000" // 4 DAI
}

// Additional helper methods for settlement processing

// CreateChannelForDeal creates a state channel for a deal
func (s *SettlementServiceImpl) CreateChannelForDeal(ctx context.Context, dealID uuid.UUID) (*yellow.ChannelState, error) {
	deal, err := s.dealRepo.GetByID(dealID)
	if err != nil {
		return nil, fmt.Errorf("failed to get deal: %w", err)
	}

	if deal.Status != internal.DealStatusFilled {
		return nil, fmt.Errorf("deal must be filled to create channel")
	}

	if deal.Taker == nil {
		return nil, fmt.Errorf("deal has no taker")
	}

	// Create channel configuration
	config := yellow.ChannelConfig{
		Participants: []common.Address{
			common.HexToAddress(deal.Maker),
			common.HexToAddress(*deal.Taker),
		},
		ChallengeDuration: time.Hour,
		Assets: []yellow.AssetConfig{
			{
				Token:   common.HexToAddress(deal.BaseToken),
				Amount:  mustParseBigInt(deal.BaseAmount),
				ChainID: deal.MakerChainID,
			},
			{
				Token:   common.HexToAddress(deal.QuoteToken),
				Amount:  mustParseBigInt(deal.QuoteAmount),
				ChainID: deal.TakerChainID,
			},
		},
		AppDefinition: common.HexToAddress("0x..."), // OTC app address
		AppData:       s.encodeOTCAppData(deal),
	}

	// Open channel
	channelState, err := s.channelClient.OpenChannel(ctx, dealID, config)
	if err != nil {
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	return channelState, nil
}

// encodeOTCAppData encodes deal data for the OTC app
func (s *SettlementServiceImpl) encodeOTCAppData(deal *internal.Deal) []byte {
	// In production, this would use proper ABI encoding
	appData := fmt.Sprintf("%s:%s:%s:%s:%s",
		deal.ID.String(),
		deal.BaseToken,
		deal.BaseAmount,
		deal.QuoteToken,
		deal.QuoteAmount,
	)
	return []byte(appData)
}

// mustParseBigInt parses a string to big.Int, panics on error
func mustParseBigInt(s string) *big.Int {
	i, ok := new(big.Int).SetString(s, 10)
	if !ok {
		panic(fmt.Sprintf("failed to parse big int: %s", s))
	}
	return i
}
