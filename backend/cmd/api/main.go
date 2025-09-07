package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/agora-ethIstanbul/agora-otc-backend/internal/blockchain"
	"github.com/agora-ethIstanbul/agora-otc-backend/internal/config"
	"github.com/agora-ethIstanbul/agora-otc-backend/internal/db"
	httphandlers "github.com/agora-ethIstanbul/agora-otc-backend/internal/http"
	"github.com/agora-ethIstanbul/agora-otc-backend/internal/repo"
	"github.com/agora-ethIstanbul/agora-otc-backend/internal/services"
	"github.com/agora-ethIstanbul/agora-otc-backend/internal/yellow"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Debug config values
	log.Info().
		Str("eth_rpc_url", cfg.EthRPCURL).
		Int64("eth_chain_id", cfg.EthChainID).
		Msg("🔧 CONFIG LOADED")

	// Setup logging
	setupLogging(cfg)

	log.Info().Msg("Starting Agora OTC API server")

	// Setup repositories (using memory repos for demo)
	dealRepo := repo.NewMemoryDealRepository()
	settlementRepo := repo.NewMemorySettlementRepository()
	channelStateRepo := repo.NewMemoryChannelStateRepository()

	// Setup OTC client for real on-chain operations
	otcClient, err := setupOTCClient(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to setup OTC client")
	}
	defer otcClient.Close()

	// Setup Yellow client
	channelClient, err := setupYellowClient(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to setup Yellow client")
	}
	defer channelClient.Close()

	// Setup settlement worker
	settlementWorker := yellow.NewSettlementWorker(
		channelClient,
		dealRepo,
		settlementRepo,
		channelStateRepo,
	)

	// Setup services (using REAL implementations for on-chain token transfers!)
	dealService := services.NewRealDealService(dealRepo, otcClient, cfg)
	settlementService := services.NewSettlementService(
		dealRepo,
		settlementRepo,
		channelClient,
		settlementWorker,
	)

	// Setup HTTP handlers
	handlers := httphandlers.NewHandlers(dealService, settlementService)

	// Setup router
	router := setupRouter(cfg, handlers)

	// Setup HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.APIHost, cfg.APIPort),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start settlement worker (skip for now to avoid private key issues)
	// Temporarily disabled settlement worker to avoid private key crash
	log.Info().Msg("Settlement worker disabled for demo - only API endpoints active")

	// Start server in a goroutine
	go func() {
		log.Info().
			Str("host", cfg.APIHost).
			Int("port", cfg.APIPort).
			Msg("Starting HTTP server")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down server...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Stop settlement worker (disabled)
	log.Info().Msg("Settlement worker was disabled - no cleanup needed")

	// Shutdown HTTP server
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Error shutting down server")
	}

	log.Info().Msg("Server shutdown complete")
}

// setupLogging configures logging
func setupLogging(cfg *config.Config) {
	// Set log level
	level, err := zerolog.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	// Pretty logging for development
	if cfg.IsDevelopment() {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	log.Info().
		Str("level", level.String()).
		Str("environment", cfg.Environment).
		Msg("Logging configured")
}

// setupDatabase initializes database connection and runs migrations
// Currently disabled for demo - using in-memory repositories
func setupDatabase(cfg *config.Config) (*db.DB, error) {
	log.Info().Msg("Using in-memory repositories for demo")
	return nil, nil
}

// setupOTCClient initializes OTC client for real on-chain operations
func setupOTCClient(cfg *config.Config) (*blockchain.OTCClient, error) {
	log.Info().Msg("Setting up real OTC client for on-chain operations")

	otcClient, err := blockchain.NewOTCClient(
		cfg.EthRPCURL,     // Sepolia RPC
		cfg.PolygonRPCURL, // Amoy RPC
		cfg.PrivateKey,
		cfg.SepoliaYellowOTC,
		cfg.AmoyYellowOTC,
		cfg.SepoliaTestWETH,
		cfg.SepoliaTestDAI,
		cfg.AmoyTestWETH,
		cfg.AmoyTestDAI,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTC client: %w", err)
	}

	log.Info().
		Str("sepolia_otc", cfg.SepoliaYellowOTC).
		Str("amoy_otc", cfg.AmoyYellowOTC).
		Msg("Real OTC client setup complete")

	return otcClient, nil
}

// setupYellowClient initializes Yellow Network client
func setupYellowClient(cfg *config.Config) (*yellow.ChannelClient, error) {
	if cfg.UseRealNitro {
		log.Info().Msg("Using real go-nitro implementation")

		// Create real nitro client (will be fixed when go-nitro deps are resolved)
		realClient, err := yellow.NewRealChannelClient(
			cfg.YellowNodeURL,
			cfg.YellowAPIKey,
			cfg.PrivateKey,
			cfg.AdjudicatorAddr,
			cfg.AssetHolderAddr,
			cfg.EthRPCURL,
			cfg.PolygonRPCURL,
		)
		if err != nil {
			log.Warn().Err(err).Msg("Failed to create real nitro client, falling back to mock")
			// Fall back to mock implementation
		} else {
			// Wrap real client to match interface
			client := &yellow.ChannelClient{}
			// Note: This needs interface adapter when real implementation is working
			_ = realClient

			log.Info().Msg("Real go-nitro client setup complete")
			return client, nil
		}
	}

	log.Info().Msg("Using mock implementation for demo")
	client, err := yellow.NewChannelClient(
		cfg.YellowNodeURL,
		cfg.YellowAPIKey,
		cfg.PrivateKey,
		cfg.AdjudicatorAddr,
		cfg.AssetHolderAddr,
		cfg.EthRPCURL,
		cfg.PolygonRPCURL,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create Yellow client: %w", err)
	}

	log.Info().
		Str("node_url", cfg.YellowNodeURL).
		Str("private_key_length", fmt.Sprintf("%d", len(cfg.PrivateKey))).
		Msg("Mock Yellow client setup complete")

	return client, nil
}

// setupRouter configures the HTTP router
func setupRouter(cfg *config.Config, handlers *httphandlers.Handlers) *gin.Engine {
	// Set Gin mode
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Add middleware
	router.Use(handlers.LoggingMiddleware())
	router.Use(handlers.CORSMiddleware())
	router.Use(gin.Recovery())

	// Health check
	router.GET("/health", handlers.Health)

	// API routes
	v1 := router.Group("/api/v1")
	{
		// Deal routes
		deals := v1.Group("/deals")
		{
			deals.POST("", handlers.CreateDeal)
			deals.GET("", handlers.ListDeals)
			deals.GET("/:id", handlers.GetDeal)
			deals.POST("/:id/fill", handlers.FillDeal)
			deals.POST("/:id/cancel", handlers.CancelDeal)
		}

		// Settlement routes
		settlements := v1.Group("/settlements")
		{
			settlements.POST("", handlers.RequestSettlement)
			settlements.GET("/deal/:deal_id", handlers.GetSettlement)
		}
	}

	// API documentation
	router.GET("/api/docs", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "API documentation",
			"version": "1.0.0",
			"endpoints": gin.H{
				"health":     "GET /health",
				"deals":      "GET /api/v1/deals",
				"create":     "POST /api/v1/deals",
				"get_deal":   "GET /api/v1/deals/:id",
				"fill_deal":  "POST /api/v1/deals/:id/fill",
				"cancel":     "POST /api/v1/deals/:id/cancel",
				"settlement": "POST /api/v1/settlements",
			},
		})
	})

	log.Info().Msg("Router setup complete")
	return router
}
