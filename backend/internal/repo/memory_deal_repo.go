package repo

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/agora-ethIstanbul/agora-otc-backend/internal"
	"github.com/google/uuid"
)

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

// MemoryDealRepository is an in-memory implementation for demo purposes
type MemoryDealRepository struct {
	deals map[uuid.UUID]*internal.Deal
	mutex sync.RWMutex
}

// NewMemoryDealRepository creates a new in-memory deal repository
func NewMemoryDealRepository() *MemoryDealRepository {
	return &MemoryDealRepository{
		deals: make(map[uuid.UUID]*internal.Deal),
	}
}

// Create creates a new deal
func (r *MemoryDealRepository) Create(deal *internal.Deal) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	deal.CreatedAt = time.Now()
	deal.UpdatedAt = time.Now()
	r.deals[deal.ID] = deal
	return nil
}

// GetByID retrieves a deal by ID
func (r *MemoryDealRepository) GetByID(id uuid.UUID) (*internal.Deal, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	deal, exists := r.deals[id]
	if !exists {
		return nil, fmt.Errorf("deal not found: %s", id.String())
	}

	// Return a copy
	dealCopy := *deal
	return &dealCopy, nil
}

// List retrieves deals with filters and pagination
func (r *MemoryDealRepository) List(filters DealFilters, limit, offset int) ([]*internal.Deal, int, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var filteredDeals []*internal.Deal

	for _, deal := range r.deals {
		if r.matchesFilters(deal, filters) {
			dealCopy := *deal
			filteredDeals = append(filteredDeals, &dealCopy)
		}
	}

	total := len(filteredDeals)

	// Apply pagination
	start := offset
	end := offset + limit
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	if start >= end {
		return []*internal.Deal{}, total, nil
	}

	return filteredDeals[start:end], total, nil
}

// UpdateStatus updates deal status
func (r *MemoryDealRepository) UpdateStatus(id uuid.UUID, status internal.DealStatus, taker *string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	deal, exists := r.deals[id]
	if !exists {
		return fmt.Errorf("deal not found: %s", id.String())
	}

	deal.Status = status
	deal.UpdatedAt = time.Now()

	if taker != nil {
		deal.Taker = taker
		if status == internal.DealStatusFilled {
			now := time.Now()
			deal.FilledAt = &now
		}
	}

	return nil
}

// MarkSettled marks a deal as settled
func (r *MemoryDealRepository) MarkSettled(id uuid.UUID, txHash string, blockNumber int64) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	deal, exists := r.deals[id]
	if !exists {
		return fmt.Errorf("deal not found: %s", id.String())
	}

	deal.Status = internal.DealStatusSettled
	deal.TxHash = &txHash
	deal.BlockNumber = &blockNumber
	now := time.Now()
	deal.SettledAt = &now
	deal.UpdatedAt = now

	return nil
}

// IsWhitelisted checks if an address is whitelisted for a private deal
func (r *MemoryDealRepository) IsWhitelisted(dealID uuid.UUID, address string) (bool, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	deal, exists := r.deals[dealID]
	if !exists {
		return false, fmt.Errorf("deal not found")
	}

	// Public deals are accessible to everyone
	if deal.Visibility == internal.VisibilityPublic {
		return true, nil
	}

	// Check if address is in whitelist
	for _, whitelistedAddr := range deal.Whitelist {
		if strings.EqualFold(whitelistedAddr, address) {
			return true, nil
		}
	}

	return false, nil
}

// matchesFilters checks if a deal matches the given filters
func (r *MemoryDealRepository) matchesFilters(deal *internal.Deal, filters DealFilters) bool {
	if filters.Status != nil && deal.Status != *filters.Status {
		return false
	}

	if filters.Visibility != nil && deal.Visibility != *filters.Visibility {
		return false
	}

	if filters.Maker != nil && !strings.EqualFold(deal.Maker, *filters.Maker) {
		return false
	}

	if filters.Taker != nil {
		if deal.Taker == nil || !strings.EqualFold(*deal.Taker, *filters.Taker) {
			return false
		}
	}

	if filters.MakerChainID != nil && deal.MakerChainID != *filters.MakerChainID {
		return false
	}

	if filters.TakerChainID != nil && deal.TakerChainID != *filters.TakerChainID {
		return false
	}

	if filters.BaseToken != nil && !strings.EqualFold(deal.BaseToken, *filters.BaseToken) {
		return false
	}

	if filters.QuoteToken != nil && !strings.EqualFold(deal.QuoteToken, *filters.QuoteToken) {
		return false
	}

	if filters.NotExpired && time.Now().After(deal.Expiry) {
		return false
	}

	return true
}
