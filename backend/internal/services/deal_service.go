package services

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/agora-ethIstanbul/agora-otc-backend/internal"
	"github.com/agora-ethIstanbul/agora-otc-backend/internal/repo"
	"github.com/agora-ethIstanbul/agora-otc-backend/internal/yellow"
	"github.com/ethereum/go-ethereum/common"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// DealService handles deal-related business logic
type DealService interface {
	CreateDeal(ctx context.Context, makerAddr string, req internal.CreateDealRequest) (*internal.Deal, error)
	GetDeal(ctx context.Context, dealID uuid.UUID, userAddr string) (*internal.Deal, error)
	ListDeals(ctx context.Context, filters DealFilters, limit, offset int, userAddr string) ([]*internal.Deal, int, error)
	FillDeal(ctx context.Context, dealID uuid.UUID, takerAddr, proof string) error
	CancelDeal(ctx context.Context, dealID uuid.UUID, makerAddr string) error
}

// DealFilters represents filters for deal queries
type DealFilters struct {
	Status       *internal.DealStatus
	Visibility   *internal.Visibility
	Maker        *string
	Taker        *string
	MakerChainID *int64
	TakerChainID *int64
	BaseToken    *string
	QuoteToken   *string
	NotExpired   bool
}

// DealServiceImpl implements DealService
type DealServiceImpl struct {
	dealRepo         DealRepository
	settlementWorker *yellow.SettlementWorker
}

// DealRepository interface for deal data access
type DealRepository interface {
	Create(deal *internal.Deal) error
	GetByID(id uuid.UUID) (*internal.Deal, error)
	List(filters repo.DealFilters, limit, offset int) ([]*internal.Deal, int, error)
	UpdateStatus(id uuid.UUID, status internal.DealStatus, taker *string) error
	IsWhitelisted(dealID uuid.UUID, address string) (bool, error)
}

// NewDealService creates a new deal service
func NewDealService(dealRepo DealRepository, settlementWorker *yellow.SettlementWorker) DealService {
	return &DealServiceImpl{
		dealRepo:         dealRepo,
		settlementWorker: settlementWorker,
	}
}

// CreateDeal creates a new OTC deal
func (s *DealServiceImpl) CreateDeal(ctx context.Context, makerAddr string, req internal.CreateDealRequest) (*internal.Deal, error) {
	log.Info().
		Str("maker", makerAddr).
		Str("base_token", req.BaseToken).
		Str("quote_token", req.QuoteToken).
		Msg("Creating new deal")

	// Validate request
	if err := s.validateCreateDealRequest(req); err != nil {
		return nil, fmt.Errorf("invalid deal request: %w", err)
	}

	// Validate maker address
	if !common.IsHexAddress(makerAddr) {
		return nil, fmt.Errorf("invalid maker address: %s", makerAddr)
	}

	// Create deal entity
	deal := &internal.Deal{
		ID:           uuid.New(),
		Maker:        strings.ToLower(makerAddr),
		BaseToken:    strings.ToLower(req.BaseToken),
		BaseAmount:   req.BaseAmount,
		QuoteToken:   strings.ToLower(req.QuoteToken),
		QuoteAmount:  req.QuoteAmount,
		MakerChainID: req.MakerChainID,
		TakerChainID: req.TakerChainID,
		Visibility:   req.Visibility,
		Whitelist:    internal.StringArray(req.Whitelist),
		Expiry:       time.Now().Add(time.Duration(req.ExpiryHours) * time.Hour),
		Nonce:        time.Now().Unix(),
		Status:       internal.DealStatusPending,
	}

	// Normalize whitelist addresses
	for i, addr := range deal.Whitelist {
		if !common.IsHexAddress(addr) {
			return nil, fmt.Errorf("invalid whitelist address: %s", addr)
		}
		deal.Whitelist[i] = strings.ToLower(addr)
	}

	// Save to database
	if err := s.dealRepo.Create(deal); err != nil {
		return nil, fmt.Errorf("failed to create deal: %w", err)
	}

	log.Info().
		Str("deal_id", deal.ID.String()).
		Str("maker", makerAddr).
		Msg("Deal created successfully")

	return deal, nil
}

// GetDeal retrieves a deal by ID
func (s *DealServiceImpl) GetDeal(ctx context.Context, dealID uuid.UUID, userAddr string) (*internal.Deal, error) {
	deal, err := s.dealRepo.GetByID(dealID)
	if err != nil {
		return nil, fmt.Errorf("failed to get deal: %w", err)
	}

	// Check access permissions for private deals
	if deal.Visibility == internal.VisibilityPrivate && userAddr != "" {
		// Allow maker and taker to view
		if !strings.EqualFold(deal.Maker, userAddr) &&
			(deal.Taker == nil || !strings.EqualFold(*deal.Taker, userAddr)) {
			// Check whitelist
			authorized, err := s.dealRepo.IsWhitelisted(dealID, userAddr)
			if err != nil {
				return nil, fmt.Errorf("failed to check authorization: %w", err)
			}
			if !authorized {
				return nil, fmt.Errorf("not authorized to view this deal")
			}
		}
	}

	return deal, nil
}

// ListDeals lists deals with filters
func (s *DealServiceImpl) ListDeals(ctx context.Context, filters DealFilters, limit, offset int, userAddr string) ([]*internal.Deal, int, error) {
	// Convert filters to repository format
	repoFilters := repo.DealFilters{
		Status:       filters.Status,
		Visibility:   filters.Visibility,
		Maker:        filters.Maker,
		Taker:        filters.Taker,
		MakerChainID: filters.MakerChainID,
		TakerChainID: filters.TakerChainID,
		BaseToken:    filters.BaseToken,
		QuoteToken:   filters.QuoteToken,
		NotExpired:   filters.NotExpired,
	}

	// For unauthenticated users, only show public deals
	if userAddr == "" {
		visibility := internal.VisibilityPublic
		repoFilters.Visibility = &visibility
	}

	deals, total, err := s.dealRepo.List(repoFilters, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list deals: %w", err)
	}

	// Filter private deals for authenticated users
	if userAddr != "" {
		filteredDeals := make([]*internal.Deal, 0, len(deals))
		for _, deal := range deals {
			if deal.Visibility == internal.VisibilityPublic {
				filteredDeals = append(filteredDeals, deal)
			} else if deal.Visibility == internal.VisibilityPrivate {
				// Check if user is authorized
				if strings.EqualFold(deal.Maker, userAddr) ||
					(deal.Taker != nil && strings.EqualFold(*deal.Taker, userAddr)) {
					filteredDeals = append(filteredDeals, deal)
				} else {
					// Check whitelist
					authorized, _ := s.dealRepo.IsWhitelisted(deal.ID, userAddr)
					if authorized {
						filteredDeals = append(filteredDeals, deal)
					}
				}
			}
		}
		deals = filteredDeals
	}

	return deals, total, nil
}

// FillDeal fills an existing deal
func (s *DealServiceImpl) FillDeal(ctx context.Context, dealID uuid.UUID, takerAddr, proof string) error {
	log.Info().
		Str("deal_id", dealID.String()).
		Str("taker", takerAddr).
		Msg("Filling deal")

	// Validate taker address
	if !common.IsHexAddress(takerAddr) {
		return fmt.Errorf("invalid taker address: %s", takerAddr)
	}

	takerAddr = strings.ToLower(takerAddr)

	// Get deal
	deal, err := s.dealRepo.GetByID(dealID)
	if err != nil {
		return fmt.Errorf("failed to get deal: %w", err)
	}

	// Validate deal state
	if deal.Status != internal.DealStatusPending {
		return fmt.Errorf("deal is not in pending status: %s", deal.Status)
	}

	if time.Now().After(deal.Expiry) {
		return fmt.Errorf("deal has expired")
	}

	if strings.EqualFold(deal.Maker, takerAddr) {
		return fmt.Errorf("maker cannot fill their own deal")
	}

	// Check authorization for private deals
	if deal.Visibility == internal.VisibilityPrivate {
		authorized, err := s.dealRepo.IsWhitelisted(dealID, takerAddr)
		if err != nil {
			return fmt.Errorf("failed to check authorization: %w", err)
		}
		if !authorized {
			return fmt.Errorf("taker not whitelisted for this deal")
		}
	}

	// Update deal status
	if err := s.dealRepo.UpdateStatus(dealID, internal.DealStatusFilled, &takerAddr); err != nil {
		return fmt.Errorf("failed to update deal status: %w", err)
	}

	// Submit settlement job
	settlementJob := yellow.SettlementJob{
		Type:       yellow.JobTypeOpenChannel,
		DealID:     dealID,
		Priority:   1,
		MaxRetries: 3,
	}

	if err := s.settlementWorker.SubmitJob(settlementJob); err != nil {
		log.Error().Err(err).Str("deal_id", dealID.String()).Msg("Failed to submit settlement job")
		// Don't fail the fill operation, just log the error
	}

	log.Info().
		Str("deal_id", dealID.String()).
		Str("taker", takerAddr).
		Msg("Deal filled successfully")

	return nil
}

// CancelDeal cancels an existing deal
func (s *DealServiceImpl) CancelDeal(ctx context.Context, dealID uuid.UUID, makerAddr string) error {
	log.Info().
		Str("deal_id", dealID.String()).
		Str("maker", makerAddr).
		Msg("Canceling deal")

	// Get deal
	deal, err := s.dealRepo.GetByID(dealID)
	if err != nil {
		return fmt.Errorf("failed to get deal: %w", err)
	}

	// Validate maker
	if !strings.EqualFold(deal.Maker, makerAddr) {
		return fmt.Errorf("only the maker can cancel the deal")
	}

	// Validate deal state
	if deal.Status != internal.DealStatusPending {
		return fmt.Errorf("only pending deals can be canceled")
	}

	// Update deal status
	if err := s.dealRepo.UpdateStatus(dealID, internal.DealStatusCanceled, nil); err != nil {
		return fmt.Errorf("failed to update deal status: %w", err)
	}

	log.Info().
		Str("deal_id", dealID.String()).
		Str("maker", makerAddr).
		Msg("Deal canceled successfully")

	return nil
}

// validateCreateDealRequest validates the create deal request
func (s *DealServiceImpl) validateCreateDealRequest(req internal.CreateDealRequest) error {
	// Validate token addresses
	if !common.IsHexAddress(req.BaseToken) {
		return fmt.Errorf("invalid base token address: %s", req.BaseToken)
	}

	if !common.IsHexAddress(req.QuoteToken) {
		return fmt.Errorf("invalid quote token address: %s", req.QuoteToken)
	}

	// Validate amounts
	baseAmount, ok := new(big.Int).SetString(req.BaseAmount, 10)
	if !ok || baseAmount.Sign() <= 0 {
		return fmt.Errorf("invalid base amount: %s", req.BaseAmount)
	}

	quoteAmount, ok := new(big.Int).SetString(req.QuoteAmount, 10)
	if !ok || quoteAmount.Sign() <= 0 {
		return fmt.Errorf("invalid quote amount: %s", req.QuoteAmount)
	}

	// Validate chain IDs
	if req.MakerChainID <= 0 {
		return fmt.Errorf("invalid maker chain ID: %d", req.MakerChainID)
	}

	if req.TakerChainID <= 0 {
		return fmt.Errorf("invalid taker chain ID: %d", req.TakerChainID)
	}

	if req.MakerChainID == req.TakerChainID {
		return fmt.Errorf("maker and taker chain IDs must be different")
	}

	// Validate tokens are different if on same chain (shouldn't happen due to above check)
	if strings.EqualFold(req.BaseToken, req.QuoteToken) {
		return fmt.Errorf("base and quote tokens cannot be the same")
	}

	// Validate visibility and whitelist
	if req.Visibility == internal.VisibilityPrivate && len(req.Whitelist) == 0 {
		return fmt.Errorf("private deals must have a whitelist")
	}

	// Validate expiry
	if req.ExpiryHours < 1 || req.ExpiryHours > 720 { // 1 hour to 30 days
		return fmt.Errorf("expiry must be between 1 and 720 hours")
	}

	return nil
}
