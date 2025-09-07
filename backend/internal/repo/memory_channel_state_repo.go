package repo

import (
	"fmt"
	"sync"
	"time"

	"github.com/agora-ethIstanbul/agora-otc-backend/internal"
)

// MemoryChannelStateRepository is an in-memory implementation for demo purposes
type MemoryChannelStateRepository struct {
	states map[string]*internal.ChannelState
	mutex  sync.RWMutex
}

// NewMemoryChannelStateRepository creates a new in-memory channel state repository
func NewMemoryChannelStateRepository() *MemoryChannelStateRepository {
	return &MemoryChannelStateRepository{
		states: make(map[string]*internal.ChannelState),
	}
}

// Create creates a new channel state
func (r *MemoryChannelStateRepository) Create(state *internal.ChannelState) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	state.CreatedAt = time.Now()
	state.UpdatedAt = time.Now()
	r.states[state.ChannelID] = state
	return nil
}

// GetByChannelID retrieves channel state by channel ID
func (r *MemoryChannelStateRepository) GetByChannelID(channelID string) (*internal.ChannelState, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	state, exists := r.states[channelID]
	if !exists {
		return nil, fmt.Errorf("channel state not found: %s", channelID)
	}

	// Return a copy
	stateCopy := *state
	return &stateCopy, nil
}

// Update updates channel state
func (r *MemoryChannelStateRepository) Update(state *internal.ChannelState) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	existing, exists := r.states[state.ChannelID]
	if !exists {
		return fmt.Errorf("channel state not found: %s", state.ChannelID)
	}

	// Update fields
	existing.TurnNum = state.TurnNum
	existing.IsFinal = state.IsFinal
	existing.Outcome = state.Outcome
	existing.AppData = state.AppData
	existing.Signatures = state.Signatures
	existing.StateHash = state.StateHash
	existing.UpdatedAt = time.Now()

	return nil
}
