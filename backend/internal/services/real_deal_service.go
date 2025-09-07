package services

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/agora-ethIstanbul/agora-otc-backend/internal"
	"github.com/agora-ethIstanbul/agora-otc-backend/internal/blockchain"
	"github.com/agora-ethIstanbul/agora-otc-backend/internal/config"
	"github.com/agora-ethIstanbul/agora-otc-backend/internal/repo"
	"github.com/agora-ethIstanbul/agora-otc-backend/internal/yellow"
	"github.com/ethereum/go-ethereum/common"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// RealDealService implements DealService with actual on-chain operations
type RealDealService struct {
	dealRepo  DealRepository
	otcClient *blockchain.OTCClient
	yellowAPI *yellow.YellowAPIClient
	config    *config.Config
}

// NewRealDealService creates a new real deal service
func NewRealDealService(dealRepo DealRepository, otcClient *blockchain.OTCClient, cfg *config.Config) DealService {
	// Initialize Yellow Network ERC-7824 Nitrolite client
	yellowAPI := yellow.NewYellowAPIClient(cfg.YellowNodeURL, cfg.YellowAPIKey)

	return &RealDealService{
		dealRepo:  dealRepo,
		otcClient: otcClient,
		yellowAPI: yellowAPI,
		config:    cfg,
	}
}

// CreateDeal creates a new OTC deal with real on-chain operations
func (s *RealDealService) CreateDeal(ctx context.Context, makerAddr string, req internal.CreateDealRequest) (*internal.Deal, error) {
	log.Info().
		Str("maker", makerAddr).
		Str("base_token", req.BaseToken).
		Str("quote_token", req.QuoteToken).
		Msg("Creating new deal with real on-chain operations")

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

	// STEP 1: Create ERC-7824 state channel on Yellow Network
	log.Info().
		Str("deal_id", deal.ID.String()).
		Int64("maker_chain", deal.MakerChainID).
		Int64("taker_chain", deal.TakerChainID).
		Msg("🟡 Creating ERC-7824 state channel for cross-chain OTC deal")

	// Create WebSocket Nitrolite client for real ERC-7824 integration
	wsClient, err := yellow.NewWebSocketNitroliteClient(s.config.YellowWSEndpoint, s.config.PrivateKey)
	if err != nil {
		log.Warn().Err(err).Msg("🟡 Failed to create WebSocket Nitrolite client, using fallback")
	} else {
		// REAL ERC-7824 WEBSOCKET INTEGRATION
		log.Info().Msg("🚀 Using REAL ERC-7824 Nitrolite WebSocket protocol")

		// Connect to Nitrolite broker
		if err := wsClient.Connect(ctx); err != nil {
			log.Warn().Err(err).Msg("🟡 Failed to connect to Nitrolite broker, using HTTP fallback")
		} else {
			defer wsClient.Disconnect()

			// Authenticate with broker
			if err := wsClient.AuthenticateWithBroker(ctx); err != nil {
				log.Warn().Err(err).Msg("🟡 Failed to authenticate with Nitrolite broker, using HTTP fallback")
			} else {
				// Create application session for OTC trading
				appParams := yellow.CreateAppSessionParams{
					CounterpartyAddress: "0x0000000000000000000000000000000000000000", // Will be filled by taker
					BaseToken:           deal.BaseToken,
					QuoteToken:          deal.QuoteToken,
					MakerChainID:        deal.MakerChainID,
					TakerChainID:        deal.TakerChainID,
					AppDefinition:       "OTC_TRADING_APP",
					AppData: map[string]interface{}{
						"deal_id":      deal.ID.String(),
						"base_amount":  deal.BaseAmount,
						"quote_amount": deal.QuoteAmount,
						"maker":        makerAddr,
						"expiry":       deal.Expiry.Unix(),
					},
					FundingAmounts: map[string]string{
						deal.BaseToken:  deal.BaseAmount,
						deal.QuoteToken: deal.QuoteAmount,
					},
					ChallengePeriod: 86400, // 24 hours
				}

				sessionResp, err := wsClient.CreateAppSession(ctx, appParams)
				if err != nil {
					log.Warn().Err(err).Msg("🟡 Failed to create ERC-7824 app session, using HTTP fallback")
				} else {
					log.Info().
						Str("deal_id", deal.ID.String()).
						Str("session_id", sessionResp.SessionID).
						Str("channel_id", sessionResp.ChannelID).
						Str("status", sessionResp.Status).
						Msg("✅ ERC-7824 application session created for OTC deal")

					// Send initial deal state to the session
					dealMessage := map[string]interface{}{
						"action":       "DEAL_CREATED",
						"deal_id":      deal.ID.String(),
						"maker":        makerAddr,
						"base_token":   deal.BaseToken,
						"base_amount":  deal.BaseAmount,
						"quote_token":  deal.QuoteToken,
						"quote_amount": deal.QuoteAmount,
						"maker_chain":  deal.MakerChainID,
						"taker_chain":  deal.TakerChainID,
						"expiry":       deal.Expiry.Unix(),
						"timestamp":    time.Now().Unix(),
					}

					if err := wsClient.SendApplicationMessage(ctx, sessionResp.SessionID, dealMessage); err != nil {
						log.Warn().Err(err).Msg("🟡 Failed to send deal message to ERC-7824 session")
					} else {
						log.Info().
							Str("session_id", sessionResp.SessionID).
							Msg("✅ Deal state synchronized via ERC-7824 state channel")
					}
				}
			}
		}
	}

	// HTTP API fallback for cross-chain sync
	yellowReq := yellow.CreateDealRequest{
		MakerAddress: makerAddr,
		BaseToken:    deal.BaseToken,
		BaseAmount:   deal.BaseAmount,
		QuoteToken:   deal.QuoteToken,
		QuoteAmount:  deal.QuoteAmount,
		MakerChainID: deal.MakerChainID,
		TakerChainID: deal.TakerChainID,
		Expiry:       deal.Expiry.Unix(),
		DealType:     "OTC",
	}

	yellowResp, err := s.yellowAPI.CreateDeal(ctx, yellowReq)
	if err != nil {
		log.Error().Err(err).Str("deal_id", deal.ID.String()).Msg("Failed to create deal on Yellow Network")
		return nil, fmt.Errorf("failed to create deal on Yellow Network: %w", err)
	}

	log.Info().
		Str("deal_id", deal.ID.String()).
		Str("yellow_deal_id", yellowResp.DealID).
		Str("channel_id", yellowResp.ChannelID).
		Msg("✅ Deal created on Yellow Network")

	// YELLOW NETWORK CROSS-CHAIN SYNC: Notify Yellow Network to sync deal across chains
	if deal.TakerChainID != deal.MakerChainID {
		syncReq := yellow.CrossChainSyncRequest{
			DealID:      yellowResp.DealID,
			ChannelID:   yellowResp.ChannelID,
			MakerChain:  deal.MakerChainID,
			TakerChain:  deal.TakerChainID,
			BaseToken:   deal.BaseToken,
			BaseAmount:  deal.BaseAmount,
			QuoteToken:  deal.QuoteToken,
			QuoteAmount: deal.QuoteAmount,
			SyncType:    "CROSS_CHAIN_OTC",
		}

		syncResp, err := s.yellowAPI.SyncCrossChain(ctx, syncReq)
		if err != nil {
			log.Warn().Err(err).Str("deal_id", deal.ID.String()).Msg("🟡 Yellow Network cross-chain sync failed, continuing with local sync")
		} else {
			log.Info().
				Str("deal_id", deal.ID.String()).
				Str("yellow_deal_id", yellowResp.DealID).
				Str("sync_status", syncResp.Status).
				Int64("maker_chain", deal.MakerChainID).
				Int64("taker_chain", deal.TakerChainID).
				Msg("✅ Yellow Network cross-chain sync completed")
		}
	}

	// STEP 2: Create deal on BOTH chains for cross-chain settlement
	log.Info().
		Str("deal_id", deal.ID.String()).
		Str("yellow_deal_id", yellowResp.DealID).
		Int64("maker_chain", deal.MakerChainID).
		Int64("taker_chain", deal.TakerChainID).
		Msg("🔗 Creating on-chain deals on BOTH chains for Yellow Network cross-chain settlement")

	dealParams := blockchain.CreateDealParams{
		BaseToken:    deal.BaseToken,
		BaseAmount:   deal.BaseAmount,
		QuoteToken:   deal.QuoteToken,
		QuoteAmount:  deal.QuoteAmount,
		MakerChainID: uint64(deal.MakerChainID),
		TakerChainID: uint64(deal.TakerChainID),
		Expiry:       big.NewInt(deal.Expiry.Unix()),
	}

	// Create deal on MAKER chain (Sepolia)
	if deal.MakerChainID == 11155111 {
		log.Info().
			Str("deal_id", deal.ID.String()).
			Int64("chain", deal.MakerChainID).
			Msg("🔗 Creating deal on MAKER chain (Sepolia)")

		result, err := s.otcClient.CreateDealOnChain(ctx, deal.ID.String(), dealParams)
		if err != nil {
			log.Error().Err(err).Str("deal_id", deal.ID.String()).Int64("chain", deal.MakerChainID).Msg("Failed to create deal on maker chain")
			return nil, fmt.Errorf("failed to create deal on maker chain: %w", err)
		}

		// Save contract deal ID from maker chain
		if result.ContractDealID != nil {
			contractDealID := result.ContractDealID.Int64()
			deal.IdNumeric = &contractDealID
			log.Info().
				Int64("contract_deal_id", contractDealID).
				Str("deal_id", deal.ID.String()).
				Str("yellow_deal_id", yellowResp.DealID).
				Int64("maker_chain", deal.MakerChainID).
				Msg("✅ Contract Deal ID saved from maker chain")
		}

		log.Info().
			Str("deal_id", deal.ID.String()).
			Str("yellow_deal_id", yellowResp.DealID).
			Str("tx_hash", result.Transaction.Hash().Hex()).
			Int64("maker_chain", deal.MakerChainID).
			Msg("✅ Deal created on MAKER chain (Sepolia)")
	}

	// YELLOW NETWORK CROSS-CHAIN SYNC: Create deal on TAKER chain (Amoy) as well
	if deal.TakerChainID == 80002 && deal.TakerChainID != deal.MakerChainID {
		log.Info().
			Str("deal_id", deal.ID.String()).
			Str("yellow_deal_id", yellowResp.DealID).
			Int64("taker_chain", deal.TakerChainID).
			Msg("🌉 YELLOW NETWORK: Creating mirror deal on TAKER chain (Amoy) for cross-chain sync")

		// Use the same contract deal ID for consistency
		var contractDealID int64
		if deal.IdNumeric != nil {
			contractDealID = *deal.IdNumeric
		} else {
			contractDealID = deal.Nonce // Fallback to nonce
		}

		// Create Amoy OTC client for taker chain
		amoyClient, err := blockchain.NewOTCClient(
			s.config.EthRPCURL,        // sepoliaRPC
			s.config.PolygonRPCURL,    // amoyRPC
			s.config.PrivateKey,       // privateKeyHex
			s.config.SepoliaYellowOTC, // sepoliaYellowOTC
			s.config.AmoyYellowOTC,    // amoyYellowOTC
			s.config.SepoliaTestWETH,  // sepoliaWETH
			s.config.SepoliaTestDAI,   // sepoliaDAI
			s.config.AmoyTestWETH,     // amoyWETH
			s.config.AmoyTestDAI,      // amoyDAI
		)
		if err != nil {
			log.Warn().Err(err).Msg("🟡 Failed to create Amoy OTC client, taker will need to create deal manually")
		} else {
			// Map Sepolia token addresses to Amoy equivalents for cross-chain deal
			amoyDealParams := dealParams

			// Map base token (WETH): Sepolia -> Amoy
			if dealParams.BaseToken == s.config.SepoliaTestWETH {
				amoyDealParams.BaseToken = s.config.AmoyTestWETH
				log.Info().
					Str("sepolia_weth", dealParams.BaseToken).
					Str("amoy_weth", amoyDealParams.BaseToken).
					Msg("🔄 Mapped base token: Sepolia WETH -> Amoy WETH")
			}

			// Map quote token (DAI): Sepolia -> Amoy
			if dealParams.QuoteToken == s.config.SepoliaTestDAI {
				amoyDealParams.QuoteToken = s.config.AmoyTestDAI
				log.Info().
					Str("sepolia_dai", dealParams.QuoteToken).
					Str("amoy_dai", amoyDealParams.QuoteToken).
					Msg("🔄 Mapped quote token: Sepolia DAI -> Amoy DAI")
			}

			// Create the cross-chain deal on Amoy with mapped token addresses
			// Use TakerChainID for Amoy deal creation
			amoyDealParams.MakerChainID = uint64(deal.TakerChainID) // Set to Amoy chain ID for contract call
			amoyResult, err := amoyClient.CreateDealOnChain(ctx, deal.ID.String(), amoyDealParams)
			if err != nil {
				log.Warn().Err(err).
					Str("deal_id", deal.ID.String()).
					Int64("taker_chain", deal.TakerChainID).
					Str("amoy_base_token", amoyDealParams.BaseToken).
					Str("amoy_quote_token", amoyDealParams.QuoteToken).
					Msg("🟡 Failed to create mirror deal on taker chain, Yellow Network sync incomplete")
			} else {
				log.Info().
					Str("deal_id", deal.ID.String()).
					Str("yellow_deal_id", yellowResp.DealID).
					Str("amoy_tx_hash", amoyResult.Transaction.Hash().Hex()).
					Int64("taker_chain", deal.TakerChainID).
					Int64("sepolia_deal_id", contractDealID).
					Msg("✅ YELLOW NETWORK: Mirror deal created on TAKER chain (Amoy) - Cross-chain sync complete!")

				// Log the Amoy contract deal ID for verification
				if amoyResult.ContractDealID != nil {
					log.Info().
						Int64("amoy_contract_deal_id", amoyResult.ContractDealID.Int64()).
						Int64("sepolia_contract_deal_id", contractDealID).
						Str("deal_id", deal.ID.String()).
						Msg("🔍 Cross-chain deal IDs for verification")
				}
			}
		}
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
func (s *RealDealService) GetDeal(ctx context.Context, dealID uuid.UUID, userAddr string) (*internal.Deal, error) {
	deal, err := s.dealRepo.GetByID(dealID)
	if err != nil {
		return nil, fmt.Errorf("failed to get deal: %w", err)
	}

	// Check visibility and authorization
	if deal.Visibility == internal.VisibilityPrivate {
		userAddr = strings.ToLower(userAddr)
		if !strings.EqualFold(deal.Maker, userAddr) &&
			(deal.Taker == nil || !strings.EqualFold(*deal.Taker, userAddr)) {
			// Check whitelist
			authorized, err := s.dealRepo.IsWhitelisted(dealID, userAddr)
			if err != nil {
				return nil, fmt.Errorf("failed to check authorization: %w", err)
			}
			if !authorized {
				return nil, fmt.Errorf("deal not found") // Don't reveal it exists
			}
		}
	}

	return deal, nil
}

// ListDeals lists deals with filters
func (s *RealDealService) ListDeals(ctx context.Context, filters DealFilters, limit, offset int, userAddr string) ([]*internal.Deal, int, error) {
	// Convert service filters to repo filters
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

	deals, _, err := s.dealRepo.List(repoFilters, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list deals: %w", err)
	}

	// Filter out private deals for unauthorized users
	filteredDeals := make([]*internal.Deal, 0, len(deals))
	userAddr = strings.ToLower(userAddr)

	for _, deal := range deals {
		if deal.Visibility == internal.VisibilityPublic ||
			strings.EqualFold(deal.Maker, userAddr) ||
			(deal.Taker != nil && strings.EqualFold(*deal.Taker, userAddr)) {
			filteredDeals = append(filteredDeals, deal)
		} else if deal.Visibility == internal.VisibilityPrivate {
			// Check whitelist
			authorized, err := s.dealRepo.IsWhitelisted(deal.ID, userAddr)
			if err == nil && authorized {
				filteredDeals = append(filteredDeals, deal)
			}
		}
	}

	return filteredDeals, len(filteredDeals), nil
}

// FillDeal fills an existing deal with real on-chain operations
func (s *RealDealService) FillDeal(ctx context.Context, dealID uuid.UUID, takerAddr, proof string) error {
	log.Info().
		Str("deal_id", dealID.String()).
		Str("taker", takerAddr).
		Msg("Filling deal with real on-chain operations")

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

	// Fill deal on-chain if taker chain is supported
	if deal.TakerChainID == 11155111 || deal.TakerChainID == 80002 {
		log.Info().
			Str("deal_id", dealID.String()).
			Int64("taker_chain", deal.TakerChainID).
			Msg("Filling deal on-chain")

		// Convert dealID to big.Int (using deal index/nonce)
		dealIDInt := big.NewInt(deal.Nonce)

		// Fill deal on-chain
		tx, err := s.otcClient.FillDealOnChain(ctx, dealIDInt, uint64(deal.TakerChainID))
		if err != nil {
			log.Error().Err(err).Str("deal_id", dealID.String()).Msg("Failed to fill deal on-chain")
			return fmt.Errorf("failed to fill deal on-chain: %w", err)
		}

		log.Info().
			Str("deal_id", dealID.String()).
			Str("tx_hash", tx.Hash().Hex()).
			Msg("Deal filled on-chain successfully")

		// Trigger settlement (release base token on maker chain)
		go s.triggerSettlement(ctx, deal, takerAddr, dealIDInt)
	}

	// Update deal status
	if err := s.dealRepo.UpdateStatus(dealID, internal.DealStatusFilled, &takerAddr); err != nil {
		return fmt.Errorf("failed to update deal status: %w", err)
	}

	log.Info().
		Str("deal_id", dealID.String()).
		Str("taker", takerAddr).
		Msg("Deal filled successfully")

	return nil
}

// triggerSettlement triggers the settlement process
func (s *RealDealService) triggerSettlement(ctx context.Context, deal *internal.Deal, takerAddr string, dealIDInt *big.Int) {
	log.Info().
		Str("deal_id", deal.ID.String()).
		Str("taker", takerAddr).
		Msg("Triggering settlement")

	// Wait a bit for taker chain transaction to be confirmed
	time.Sleep(10 * time.Second)

	// Release base token on maker chain
	tx, err := s.otcClient.ReleaseBaseOnMakerChain(
		ctx,
		dealIDInt,
		common.HexToAddress(takerAddr),
		uint64(deal.MakerChainID),
	)
	if err != nil {
		log.Error().Err(err).Str("deal_id", deal.ID.String()).Msg("Failed to release base token")
		return
	}

	log.Info().
		Str("deal_id", deal.ID.String()).
		Str("tx_hash", tx.Hash().Hex()).
		Msg("Base token released successfully")
}

// CancelDeal cancels an existing deal
func (s *RealDealService) CancelDeal(ctx context.Context, dealID uuid.UUID, makerAddr string) error {
	// Validate maker address
	if !common.IsHexAddress(makerAddr) {
		return fmt.Errorf("invalid maker address: %s", makerAddr)
	}

	makerAddr = strings.ToLower(makerAddr)

	// Get deal
	deal, err := s.dealRepo.GetByID(dealID)
	if err != nil {
		return fmt.Errorf("failed to get deal: %w", err)
	}

	// Validate authorization
	if !strings.EqualFold(deal.Maker, makerAddr) {
		return fmt.Errorf("only maker can cancel deal")
	}

	// Validate deal state
	if deal.Status != internal.DealStatusPending {
		return fmt.Errorf("can only cancel pending deals")
	}

	// Update deal status
	if err := s.dealRepo.UpdateStatus(dealID, internal.DealStatusCanceled, nil); err != nil {
		return fmt.Errorf("failed to update deal status: %w", err)
	}

	log.Info().
		Str("deal_id", dealID.String()).
		Str("maker", makerAddr).
		Msg("Deal cancelled successfully")

	return nil
}

// validateCreateDealRequest validates the create deal request
func (s *RealDealService) validateCreateDealRequest(req internal.CreateDealRequest) error {
	if !common.IsHexAddress(req.BaseToken) {
		return fmt.Errorf("invalid base token address")
	}

	if !common.IsHexAddress(req.QuoteToken) {
		return fmt.Errorf("invalid quote token address")
	}

	// Use big.Int for large token amounts (with 18 decimals)
	baseAmount, ok := new(big.Int).SetString(req.BaseAmount, 10)
	if !ok || baseAmount.Cmp(big.NewInt(0)) <= 0 {
		return fmt.Errorf("invalid base amount")
	}

	quoteAmount, ok := new(big.Int).SetString(req.QuoteAmount, 10)
	if !ok || quoteAmount.Cmp(big.NewInt(0)) <= 0 {
		return fmt.Errorf("invalid quote amount")
	}

	if req.MakerChainID == req.TakerChainID {
		return fmt.Errorf("maker and taker chain IDs must be different")
	}

	if req.ExpiryHours <= 0 || req.ExpiryHours > 24*7 { // Max 1 week
		return fmt.Errorf("expiry hours must be between 1 and 168 (1 week)")
	}

	if req.Visibility == internal.VisibilityPrivate && len(req.Whitelist) == 0 {
		return fmt.Errorf("private deals must have at least one whitelisted address")
	}

	return nil
}
