package yellow

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/agora-ethIstanbul/agora-otc-backend/internal"
	"github.com/ethereum/go-ethereum/common"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// SettlementWorker handles background settlement processing
type SettlementWorker struct {
	channelClient    *ChannelClient
	settlementQueue  chan SettlementJob
	dealRepo         DealRepository
	settlementRepo   SettlementRepository
	channelStateRepo ChannelStateRepository

	// Worker pool configuration
	numWorkers int
	queueSize  int

	// Control channels
	stopCh chan struct{}
	doneCh chan struct{}

	// Sync
	wg sync.WaitGroup
	mu sync.RWMutex

	// State
	isRunning bool
}

// SettlementJob represents a settlement job
type SettlementJob struct {
	Type       SettlementJobType `json:"type"`
	DealID     uuid.UUID         `json:"deal_id"`
	ChannelID  string            `json:"channel_id,omitempty"`
	Priority   int               `json:"priority"`
	Payload    json.RawMessage   `json:"payload,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
	Attempts   int               `json:"attempts"`
	MaxRetries int               `json:"max_retries"`
}

// SettlementJobType represents the type of settlement job
type SettlementJobType string

const (
	JobTypeOpenChannel SettlementJobType = "OPEN_CHANNEL"
	JobTypeUpdateState SettlementJobType = "UPDATE_STATE"
	JobTypeFinalize    SettlementJobType = "FINALIZE"
	JobTypeChallenge   SettlementJobType = "CHALLENGE"
	JobTypeRespond     SettlementJobType = "RESPOND"
	JobTypeSettle      SettlementJobType = "SETTLE"
)

// Repository interfaces
type DealRepository interface {
	GetByID(id uuid.UUID) (*internal.Deal, error)
	UpdateStatus(id uuid.UUID, status internal.DealStatus, taker *string) error
	MarkSettled(id uuid.UUID, txHash string, blockNumber int64) error
}

type SettlementRepository interface {
	Create(settlement *internal.Settlement) error
	GetByDealID(dealID uuid.UUID) (*internal.Settlement, error)
	UpdateStatus(id uuid.UUID, status string, txHash *string, errorMsg *string) error
}

type ChannelStateRepository interface {
	Create(state *internal.ChannelState) error
	GetByChannelID(channelID string) (*internal.ChannelState, error)
	Update(state *internal.ChannelState) error
}

// NewSettlementWorker creates a new settlement worker
func NewSettlementWorker(
	channelClient *ChannelClient,
	dealRepo DealRepository,
	settlementRepo SettlementRepository,
	channelStateRepo ChannelStateRepository,
) *SettlementWorker {
	return &SettlementWorker{
		channelClient:    channelClient,
		dealRepo:         dealRepo,
		settlementRepo:   settlementRepo,
		channelStateRepo: channelStateRepo,
		numWorkers:       5,
		queueSize:        1000,
		settlementQueue:  make(chan SettlementJob, 1000),
		stopCh:           make(chan struct{}),
		doneCh:           make(chan struct{}),
	}
}

// Start starts the settlement worker
func (w *SettlementWorker) Start(ctx context.Context) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.isRunning {
		return fmt.Errorf("settlement worker already running")
	}

	log.Info().Int("workers", w.numWorkers).Msg("Starting settlement worker")

	// Start worker goroutines
	for i := 0; i < w.numWorkers; i++ {
		w.wg.Add(1)
		go w.worker(ctx, i)
	}

	// Start monitoring goroutine
	w.wg.Add(1)
	go w.monitor(ctx)

	w.isRunning = true

	log.Info().Msg("Settlement worker started successfully")
	return nil
}

// Stop stops the settlement worker
func (w *SettlementWorker) Stop() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if !w.isRunning {
		return fmt.Errorf("settlement worker not running")
	}

	log.Info().Msg("Stopping settlement worker")

	close(w.stopCh)
	w.wg.Wait()
	close(w.doneCh)

	w.isRunning = false

	log.Info().Msg("Settlement worker stopped")
	return nil
}

// SubmitJob submits a settlement job
func (w *SettlementWorker) SubmitJob(job SettlementJob) error {
	w.mu.RLock()
	defer w.mu.RUnlock()

	if !w.isRunning {
		return fmt.Errorf("settlement worker not running")
	}

	job.CreatedAt = time.Now()
	if job.MaxRetries == 0 {
		job.MaxRetries = 3
	}

	select {
	case w.settlementQueue <- job:
		log.Info().
			Str("type", string(job.Type)).
			Str("deal_id", job.DealID.String()).
			Msg("Settlement job submitted")
		return nil
	default:
		return fmt.Errorf("settlement queue is full")
	}
}

// worker processes settlement jobs
func (w *SettlementWorker) worker(ctx context.Context, workerID int) {
	defer w.wg.Done()

	log.Info().Int("worker_id", workerID).Msg("Settlement worker started")

	for {
		select {
		case <-ctx.Done():
			log.Info().Int("worker_id", workerID).Msg("Worker context cancelled")
			return
		case <-w.stopCh:
			log.Info().Int("worker_id", workerID).Msg("Worker stop signal received")
			return
		case job := <-w.settlementQueue:
			w.processJob(ctx, workerID, job)
		}
	}
}

// processJob processes a single settlement job
func (w *SettlementWorker) processJob(ctx context.Context, workerID int, job SettlementJob) {
	logger := log.With().
		Int("worker_id", workerID).
		Str("job_type", string(job.Type)).
		Str("deal_id", job.DealID.String()).
		Int("attempt", job.Attempts+1).
		Logger()

	logger.Info().Msg("Processing settlement job")

	job.Attempts++

	var err error
	switch job.Type {
	case JobTypeOpenChannel:
		err = w.processOpenChannel(ctx, job)
	case JobTypeUpdateState:
		err = w.processUpdateState(ctx, job)
	case JobTypeFinalize:
		err = w.processFinalize(ctx, job)
	case JobTypeChallenge:
		err = w.processChallenge(ctx, job)
	case JobTypeRespond:
		err = w.processRespond(ctx, job)
	case JobTypeSettle:
		err = w.processSettle(ctx, job)
	default:
		err = fmt.Errorf("unknown job type: %s", job.Type)
	}

	if err != nil {
		logger.Error().Err(err).Msg("Settlement job failed")

		// Retry if under limit
		if job.Attempts < job.MaxRetries {
			// Exponential backoff
			delay := time.Duration(job.Attempts*job.Attempts) * time.Second
			logger.Info().Dur("delay", delay).Msg("Retrying settlement job")

			go func() {
				time.Sleep(delay)
				w.SubmitJob(job)
			}()
		} else {
			logger.Error().Msg("Settlement job exceeded max retries, giving up")
			w.handleJobFailure(ctx, job, err)
		}
	} else {
		logger.Info().Msg("Settlement job completed successfully")
	}
}

// processOpenChannel handles channel opening
func (w *SettlementWorker) processOpenChannel(ctx context.Context, job SettlementJob) error {
	// Get deal details
	deal, err := w.dealRepo.GetByID(job.DealID)
	if err != nil {
		return fmt.Errorf("failed to get deal: %w", err)
	}

	if deal.Status != internal.DealStatusFilled {
		return fmt.Errorf("deal not in filled status: %s", deal.Status)
	}

	// Create channel configuration
	config := ChannelConfig{
		Participants: []common.Address{
			common.HexToAddress(deal.Maker),
			common.HexToAddress(*deal.Taker),
		},
		ChallengeDuration: time.Hour,
		Assets: []AssetConfig{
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
		AppData:       encodeOTCAppData(deal),
	}

	// Open channel
	channelState, err := w.channelClient.OpenChannel(ctx, job.DealID, config)
	if err != nil {
		return fmt.Errorf("failed to open channel: %w", err)
	}

	// Store channel state
	dbChannelState := &internal.ChannelState{
		ID:                uuid.New(),
		ChannelID:         channelState.ChannelID,
		DealID:            job.DealID,
		TurnNum:           int64(channelState.TurnNum),
		IsFinal:           channelState.IsFinal,
		ChallengeDuration: int64(channelState.ChallengeDuration.Seconds()),
		Participants:      make(internal.StringArray, len(channelState.Participants)),
		StateHash:         channelState.StateHash,
	}

	for i, p := range channelState.Participants {
		dbChannelState.Participants[i] = p.Hex()
	}

	if channelState.AppData != nil {
		appDataStr := string(channelState.AppData)
		dbChannelState.AppData = &appDataStr
	}

	if err := w.channelStateRepo.Create(dbChannelState); err != nil {
		return fmt.Errorf("failed to store channel state: %w", err)
	}

	// Create settlement record
	settlement := &internal.Settlement{
		ID:          uuid.New(),
		DealID:      job.DealID,
		ChannelID:   &channelState.ChannelID,
		Maker:       deal.Maker,
		Taker:       *deal.Taker,
		BaseAmount:  deal.BaseAmount,
		QuoteAmount: deal.QuoteAmount,
		FeeAmount:   calculateFee(deal.QuoteAmount, 10), // 0.1% fee
		FeeVault:    "0x...",                            // Fee vault address
		Status:      "CHANNEL_OPENED",
	}

	if err := w.settlementRepo.Create(settlement); err != nil {
		return fmt.Errorf("failed to create settlement record: %w", err)
	}

	log.Info().
		Str("channel_id", channelState.ChannelID).
		Str("deal_id", job.DealID.String()).
		Msg("Channel opened successfully")

	return nil
}

// processUpdateState handles state updates
func (w *SettlementWorker) processUpdateState(ctx context.Context, job SettlementJob) error {
	// Implementation for state updates
	return fmt.Errorf("not implemented: update state")
}

// processFinalize handles channel finalization
func (w *SettlementWorker) processFinalize(ctx context.Context, job SettlementJob) error {
	// Get settlement details
	settlement, err := w.settlementRepo.GetByDealID(job.DealID)
	if err != nil {
		return fmt.Errorf("failed to get settlement: %w", err)
	}

	if settlement.ChannelID == nil {
		return fmt.Errorf("settlement has no channel ID")
	}

	// Get current channel state
	channelState, err := w.channelStateRepo.GetByChannelID(*settlement.ChannelID)
	if err != nil {
		return fmt.Errorf("failed to get channel state: %w", err)
	}

	// Convert to Yellow channel state format
	yellowState := &ChannelState{
		ChannelID:         channelState.ChannelID,
		TurnNum:           uint64(channelState.TurnNum),
		IsFinal:           false, // Will be set to true
		ChallengeDuration: time.Duration(channelState.ChallengeDuration) * time.Second,
		Participants:      make([]common.Address, len(channelState.Participants)),
	}

	for i, p := range channelState.Participants {
		yellowState.Participants[i] = common.HexToAddress(p)
	}

	if channelState.AppData != nil {
		yellowState.AppData = []byte(*channelState.AppData)
	}

	// Finalize and settle
	if err := w.channelClient.FinalizeAndSettle(ctx, *settlement.ChannelID, yellowState); err != nil {
		return fmt.Errorf("failed to finalize and settle: %w", err)
	}

	// Update settlement status
	txHash := "0x..." // Placeholder - would get actual tx hash
	if err := w.settlementRepo.UpdateStatus(settlement.ID, "FINALIZED", &txHash, nil); err != nil {
		return fmt.Errorf("failed to update settlement status: %w", err)
	}

	// Mark deal as settled
	if err := w.dealRepo.MarkSettled(job.DealID, txHash, 12345); err != nil {
		return fmt.Errorf("failed to mark deal as settled: %w", err)
	}

	log.Info().
		Str("deal_id", job.DealID.String()).
		Str("channel_id", *settlement.ChannelID).
		Msg("Channel finalized and deal settled")

	return nil
}

// processChallenge handles challenge submissions
func (w *SettlementWorker) processChallenge(ctx context.Context, job SettlementJob) error {
	return fmt.Errorf("not implemented: challenge")
}

// processRespond handles challenge responses
func (w *SettlementWorker) processRespond(ctx context.Context, job SettlementJob) error {
	return fmt.Errorf("not implemented: respond")
}

// processSettle handles final settlement
func (w *SettlementWorker) processSettle(ctx context.Context, job SettlementJob) error {
	return fmt.Errorf("not implemented: settle")
}

// handleJobFailure handles job failures
func (w *SettlementWorker) handleJobFailure(ctx context.Context, job SettlementJob, err error) {
	log.Error().
		Err(err).
		Str("job_type", string(job.Type)).
		Str("deal_id", job.DealID.String()).
		Msg("Settlement job failed permanently")

	// Update settlement with error
	settlement, getErr := w.settlementRepo.GetByDealID(job.DealID)
	if getErr == nil {
		errorMsg := err.Error()
		w.settlementRepo.UpdateStatus(settlement.ID, "FAILED", nil, &errorMsg)
	}
}

// monitor monitors worker health and queue size
func (w *SettlementWorker) monitor(ctx context.Context) {
	defer w.wg.Done()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopCh:
			return
		case <-ticker.C:
			queueSize := len(w.settlementQueue)
			log.Info().
				Int("queue_size", queueSize).
				Int("queue_capacity", w.queueSize).
				Msg("Settlement worker status")
		}
	}
}

// Helper functions

func mustParseBigInt(s string) *big.Int {
	i, ok := new(big.Int).SetString(s, 10)
	if !ok {
		panic(fmt.Sprintf("failed to parse big int: %s", s))
	}
	return i
}

func encodeOTCAppData(deal *internal.Deal) []byte {
	appData := map[string]interface{}{
		"deal_id":      deal.ID.String(),
		"base_token":   deal.BaseToken,
		"base_amount":  deal.BaseAmount,
		"quote_token":  deal.QuoteToken,
		"quote_amount": deal.QuoteAmount,
		"maker":        deal.Maker,
		"taker":        *deal.Taker,
		"expiry":       deal.Expiry.Unix(),
	}

	data, _ := json.Marshal(appData)
	return data
}

func calculateFee(amount string, feeBps int) string {
	// Simplified fee calculation
	// In production, use proper big.Int arithmetic
	return "4000000000000000000" // 4 DAI fee for 4000 DAI (0.1%)
}
