package repo

import (
	"fmt"
	"sync"
	"time"

	"github.com/agora-ethIstanbul/agora-otc-backend/internal"
	"github.com/google/uuid"
)

// MemorySettlementRepository is an in-memory implementation for demo purposes
type MemorySettlementRepository struct {
	settlements map[uuid.UUID]*internal.Settlement
	mutex       sync.RWMutex
}

// NewMemorySettlementRepository creates a new in-memory settlement repository
func NewMemorySettlementRepository() *MemorySettlementRepository {
	return &MemorySettlementRepository{
		settlements: make(map[uuid.UUID]*internal.Settlement),
	}
}

// Create creates a new settlement
func (r *MemorySettlementRepository) Create(settlement *internal.Settlement) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	settlement.CreatedAt = time.Now()
	r.settlements[settlement.DealID] = settlement
	return nil
}

// GetByDealID retrieves settlement by deal ID
func (r *MemorySettlementRepository) GetByDealID(dealID uuid.UUID) (*internal.Settlement, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	settlement, exists := r.settlements[dealID]
	if !exists {
		return nil, fmt.Errorf("settlement not found for deal: %s", dealID.String())
	}

	// Return a copy
	settlementCopy := *settlement
	return &settlementCopy, nil
}

// UpdateStatus updates settlement status
func (r *MemorySettlementRepository) UpdateStatus(id uuid.UUID, status string, txHash *string, errorMsg *string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Find settlement by ID
	for _, settlement := range r.settlements {
		if settlement.ID == id {
			settlement.Status = status
			if txHash != nil {
				settlement.TxHash = txHash
			}
			if errorMsg != nil {
				settlement.ErrorMsg = errorMsg
			}
			if status == "SETTLED" {
				now := time.Now()
				settlement.SettledAt = &now
			}
			return nil
		}
	}

	return fmt.Errorf("settlement not found: %s", id.String())
}
