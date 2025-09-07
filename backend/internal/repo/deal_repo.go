package repo

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/agora-ethIstanbul/agora-otc-backend/internal"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// DealRepository handles deal-related database operations
type DealRepository struct {
	db *sql.DB
}

// NewDealRepository creates a new deal repository
func NewDealRepository(db *sql.DB) *DealRepository {
	return &DealRepository{db: db}
}

// Create creates a new deal
func (r *DealRepository) Create(deal *internal.Deal) error {
	query := `
		INSERT INTO deals (
			id, maker, base_token, base_amount, quote_token, quote_amount,
			maker_chain_id, taker_chain_id, visibility, whitelist, expiry, nonce
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING created_at, updated_at`

	err := r.db.QueryRow(
		query,
		deal.ID,
		deal.Maker,
		deal.BaseToken,
		deal.BaseAmount,
		deal.QuoteToken,
		deal.QuoteAmount,
		deal.MakerChainID,
		deal.TakerChainID,
		deal.Visibility,
		deal.Whitelist,
		deal.Expiry,
		deal.Nonce,
	).Scan(&deal.CreatedAt, &deal.UpdatedAt)

	if err != nil {
		log.Error().Err(err).Str("deal_id", deal.ID.String()).Msg("Failed to create deal")
		return fmt.Errorf("failed to create deal: %w", err)
	}

	log.Info().Str("deal_id", deal.ID.String()).Str("maker", deal.Maker).Msg("Deal created successfully")
	return nil
}

// GetByID retrieves a deal by ID
func (r *DealRepository) GetByID(id uuid.UUID) (*internal.Deal, error) {
	query := `
		SELECT id, maker, base_token, base_amount, quote_token, quote_amount,
			   maker_chain_id, taker_chain_id, visibility, whitelist, expiry, nonce,
			   status, taker, created_at, updated_at, filled_at, settled_at,
			   tx_hash, block_number
		FROM deals 
		WHERE id = $1`

	deal := &internal.Deal{}
	err := r.db.QueryRow(query, id).Scan(
		&deal.ID,
		&deal.Maker,
		&deal.BaseToken,
		&deal.BaseAmount,
		&deal.QuoteToken,
		&deal.QuoteAmount,
		&deal.MakerChainID,
		&deal.TakerChainID,
		&deal.Visibility,
		&deal.Whitelist,
		&deal.Expiry,
		&deal.Nonce,
		&deal.Status,
		&deal.Taker,
		&deal.CreatedAt,
		&deal.UpdatedAt,
		&deal.FilledAt,
		&deal.SettledAt,
		&deal.TxHash,
		&deal.BlockNumber,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("deal not found: %s", id.String())
		}
		log.Error().Err(err).Str("deal_id", id.String()).Msg("Failed to get deal by ID")
		return nil, fmt.Errorf("failed to get deal: %w", err)
	}

	return deal, nil
}

// List retrieves deals with filters and pagination
func (r *DealRepository) List(filters DealFilters, limit, offset int) ([]*internal.Deal, int, error) {
	// Build WHERE clause
	whereClause, args := r.buildWhereClause(filters)

	// Count query
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM deals WHERE %s", whereClause)
	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count deals: %w", err)
	}

	// Main query
	query := fmt.Sprintf(`
		SELECT id, maker, base_token, base_amount, quote_token, quote_amount,
			   maker_chain_id, taker_chain_id, visibility, whitelist, expiry, nonce,
			   status, taker, created_at, updated_at, filled_at, settled_at,
			   tx_hash, block_number
		FROM deals 
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`,
		whereClause, len(args)+1, len(args)+2)

	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query deals: %w", err)
	}
	defer rows.Close()

	var deals []*internal.Deal
	for rows.Next() {
		deal := &internal.Deal{}
		err := rows.Scan(
			&deal.ID,
			&deal.Maker,
			&deal.BaseToken,
			&deal.BaseAmount,
			&deal.QuoteToken,
			&deal.QuoteAmount,
			&deal.MakerChainID,
			&deal.TakerChainID,
			&deal.Visibility,
			&deal.Whitelist,
			&deal.Expiry,
			&deal.Nonce,
			&deal.Status,
			&deal.Taker,
			&deal.CreatedAt,
			&deal.UpdatedAt,
			&deal.FilledAt,
			&deal.SettledAt,
			&deal.TxHash,
			&deal.BlockNumber,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan deal row: %w", err)
		}
		deals = append(deals, deal)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating deal rows: %w", err)
	}

	return deals, total, nil
}

// UpdateStatus updates deal status
func (r *DealRepository) UpdateStatus(id uuid.UUID, status internal.DealStatus, taker *string) error {
	var query string
	var args []interface{}

	if taker != nil {
		query = `UPDATE deals SET status = $1, taker = $2, filled_at = $3, updated_at = NOW() WHERE id = $4`
		args = []interface{}{status, *taker, time.Now(), id}
	} else {
		query = `UPDATE deals SET status = $1, updated_at = NOW() WHERE id = $2`
		args = []interface{}{status, id}
	}

	result, err := r.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to update deal status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("deal not found: %s", id.String())
	}

	log.Info().Str("deal_id", id.String()).Str("status", string(status)).Msg("Deal status updated")
	return nil
}

// MarkSettled marks a deal as settled
func (r *DealRepository) MarkSettled(id uuid.UUID, txHash string, blockNumber int64) error {
	query := `
		UPDATE deals 
		SET status = 'SETTLED', settled_at = NOW(), tx_hash = $1, block_number = $2, updated_at = NOW()
		WHERE id = $3`

	result, err := r.db.Exec(query, txHash, blockNumber, id)
	if err != nil {
		return fmt.Errorf("failed to mark deal as settled: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("deal not found: %s", id.String())
	}

	log.Info().Str("deal_id", id.String()).Str("tx_hash", txHash).Msg("Deal marked as settled")
	return nil
}

// GetExpired retrieves expired deals that are still pending
func (r *DealRepository) GetExpired() ([]*internal.Deal, error) {
	query := `
		SELECT id, maker, base_token, base_amount, quote_token, quote_amount,
			   maker_chain_id, taker_chain_id, visibility, whitelist, expiry, nonce,
			   status, taker, created_at, updated_at, filled_at, settled_at,
			   tx_hash, block_number
		FROM deals 
		WHERE status = 'PENDING' AND expiry <= NOW()`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query expired deals: %w", err)
	}
	defer rows.Close()

	var deals []*internal.Deal
	for rows.Next() {
		deal := &internal.Deal{}
		err := rows.Scan(
			&deal.ID,
			&deal.Maker,
			&deal.BaseToken,
			&deal.BaseAmount,
			&deal.QuoteToken,
			&deal.QuoteAmount,
			&deal.MakerChainID,
			&deal.TakerChainID,
			&deal.Visibility,
			&deal.Whitelist,
			&deal.Expiry,
			&deal.Nonce,
			&deal.Status,
			&deal.Taker,
			&deal.CreatedAt,
			&deal.UpdatedAt,
			&deal.FilledAt,
			&deal.SettledAt,
			&deal.TxHash,
			&deal.BlockNumber,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan expired deal row: %w", err)
		}
		deals = append(deals, deal)
	}

	return deals, nil
}

// GetByMaker retrieves deals by maker address
func (r *DealRepository) GetByMaker(maker string, limit, offset int) ([]*internal.Deal, error) {
	query := `
		SELECT id, maker, base_token, base_amount, quote_token, quote_amount,
			   maker_chain_id, taker_chain_id, visibility, whitelist, expiry, nonce,
			   status, taker, created_at, updated_at, filled_at, settled_at,
			   tx_hash, block_number
		FROM deals 
		WHERE maker = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(query, maker, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query deals by maker: %w", err)
	}
	defer rows.Close()

	var deals []*internal.Deal
	for rows.Next() {
		deal := &internal.Deal{}
		err := rows.Scan(
			&deal.ID,
			&deal.Maker,
			&deal.BaseToken,
			&deal.BaseAmount,
			&deal.QuoteToken,
			&deal.QuoteAmount,
			&deal.MakerChainID,
			&deal.TakerChainID,
			&deal.Visibility,
			&deal.Whitelist,
			&deal.Expiry,
			&deal.Nonce,
			&deal.Status,
			&deal.Taker,
			&deal.CreatedAt,
			&deal.UpdatedAt,
			&deal.FilledAt,
			&deal.SettledAt,
			&deal.TxHash,
			&deal.BlockNumber,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan deal row: %w", err)
		}
		deals = append(deals, deal)
	}

	return deals, nil
}

// IsWhitelisted checks if an address is whitelisted for a private deal
func (r *DealRepository) IsWhitelisted(dealID uuid.UUID, address string) (bool, error) {
	query := `
		SELECT visibility, whitelist 
		FROM deals 
		WHERE id = $1`

	var visibility internal.Visibility
	var whitelist internal.StringArray

	err := r.db.QueryRow(query, dealID).Scan(&visibility, &whitelist)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("deal not found")
		}
		return false, fmt.Errorf("failed to check whitelist: %w", err)
	}

	// Public deals are accessible to everyone
	if visibility == internal.VisibilityPublic {
		return true, nil
	}

	// Check if address is in whitelist
	for _, whitelistedAddr := range whitelist {
		if strings.EqualFold(whitelistedAddr, address) {
			return true, nil
		}
	}

	return false, nil
}

// buildWhereClause builds WHERE clause for deal queries
func (r *DealRepository) buildWhereClause(filters DealFilters) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argCount := 0

	if filters.Status != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filters.Status)
	}

	if filters.Visibility != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("visibility = $%d", argCount))
		args = append(args, *filters.Visibility)
	}

	if filters.Maker != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("maker = $%d", argCount))
		args = append(args, *filters.Maker)
	}

	if filters.Taker != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("taker = $%d", argCount))
		args = append(args, *filters.Taker)
	}

	if filters.MakerChainID != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("maker_chain_id = $%d", argCount))
		args = append(args, *filters.MakerChainID)
	}

	if filters.TakerChainID != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("taker_chain_id = $%d", argCount))
		args = append(args, *filters.TakerChainID)
	}

	if filters.BaseToken != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("base_token = $%d", argCount))
		args = append(args, *filters.BaseToken)
	}

	if filters.QuoteToken != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("quote_token = $%d", argCount))
		args = append(args, *filters.QuoteToken)
	}

	if filters.NotExpired {
		conditions = append(conditions, "expiry > NOW()")
	}

	whereClause := "1=1"
	if len(conditions) > 0 {
		whereClause = strings.Join(conditions, " AND ")
	}

	return whereClause, args
}
