package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	// API Configuration
	APIHost string
	APIPort int

	// Database
	DatabaseURL string

	// Blockchain Configuration
	EthRPCURL      string
	PolygonRPCURL  string
	EthChainID     int64
	PolygonChainID int64

	// Sepolia Contract Addresses
	SepoliaYellowOTC string
	SepoliaTestWETH  string
	SepoliaTestDAI   string
	SepoliaTestUSDC  string

	// Polygon Amoy Contracts
	AmoyYellowOTC   string
	AmoyTestUSDC    string
	AmoyTestWETH    string
	AmoyTestDAI     string
	AmoyAdjudicator string
	AmoyAssetHolder string

	// Yellow Network Configuration
	YellowNodeURL    string
	YellowAPIKey     string
	YellowTestnetRPC string
	YellowChainID    int64
	AdjudicatorAddr  string
	AssetHolderAddr  string

	// Yellow Network Testnet
	YellowTestnetEndpoint string
	YellowWSEndpoint      string

	// Security
	PrivateKey string
	JWTSecret  string

	// Fee Configuration
	FeeVault string
	FeeBPS   int

	// Timeouts
	ChannelTimeout  int64
	ChallengePeriod int64

	// Logging
	LogLevel string

	// Implementation
	UseRealNitro bool

	// Environment
	Environment string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Try to load .env file (ignore errors in production)
	godotenv.Load()

	cfg := &Config{
		// API
		APIHost: getEnvOrDefault("API_HOST", "0.0.0.0"),
		APIPort: getEnvAsIntOrDefault("API_PORT", 8080),

		// Database
		DatabaseURL: getEnvOrDefault("PG_DSN", "postgres://localhost:5432/agora_otc?sslmode=disable"),

		// Blockchain
		EthRPCURL:      getEnvOrDefault("ETH_RPC_URL", "https://ethereum-sepolia-rpc.publicnode.com"),
		PolygonRPCURL:  getEnvOrDefault("POLYGON_RPC_URL", "https://rpc-amoy.polygon.technology"),
		EthChainID:     getEnvAsInt64OrDefault("ETH_CHAIN_ID", 11155111),
		PolygonChainID: getEnvAsInt64OrDefault("POLYGON_CHAIN_ID", 80002),

		// Sepolia Contracts (UPDATED with correct addresses)
		SepoliaYellowOTC: getEnvOrDefault("SEPOLIA_YELLOW_OTC", "0xF9620d37dCd8e7c64cDaBD8daEc21C2E72663bd4"),
		SepoliaTestWETH:  getEnvOrDefault("SEPOLIA_TEST_WETH", "0x4e36a19BAD3E0eBbcAA5e3b7fDf5fCeAAbb96Fc5"),
		SepoliaTestDAI:   getEnvOrDefault("SEPOLIA_TEST_DAI", "0x3f8d7a0986d23B560d4e0054Abb392af7C0a5C21"),
		SepoliaTestUSDC:  getEnvOrDefault("SEPOLIA_TEST_USDC", "0xD1F3850e3095E202b812fCB0933b83A59ABC78f4"),

		// Polygon Amoy Contracts
		AmoyYellowOTC:   getEnvOrDefault("AMOY_YELLOW_OTC", "0x74e9ccD25eF5b81f3237696d87820ebfAbce7A11"),
		AmoyTestUSDC:    getEnvOrDefault("AMOY_TEST_USDC", "0x61f69EE4D913F17FF0D26Ca8D8E556d2dc36F476"),
		AmoyTestWETH:    getEnvOrDefault("AMOY_TEST_WETH", "0xeABA1a2c84BCf84E5Be60AA22f54c00f804318DA"),
		AmoyTestDAI:     getEnvOrDefault("AMOY_TEST_DAI", "0xB035b9D1baC48DB3aD6945878896543aa477E112"),
		AmoyAdjudicator: getEnvOrDefault("AMOY_ADJUDICATOR", "0xbCb77DB3f4a682F8b45d16ED004318643F764260"),
		AmoyAssetHolder: getEnvOrDefault("AMOY_ASSET_HOLDER", "0xdA06c42821478a5FB7b3844faf8850B99BD3D47C"),

		// Yellow Network (Real endpoints from docs.yellow.org)
		YellowNodeURL:         getEnvOrDefault("YELLOW_NODE_URL", "https://api.yellow.org"),
		YellowAPIKey:          getEnvOrDefault("YELLOW_API_KEY", ""),
		YellowTestnetRPC:      getEnvOrDefault("YELLOW_TESTNET_RPC", "https://testnet-rpc.yellow.org"),
		YellowChainID:         getEnvAsInt64OrDefault("YELLOW_CHAIN_ID", 12648430),
		YellowTestnetEndpoint: getEnvOrDefault("YELLOW_TESTNET_ENDPOINT", "https://testnet.yellow.org"),
		YellowWSEndpoint:      getEnvOrDefault("YELLOW_WS_ENDPOINT", "wss://testnet-ws.yellow.org"),
		AdjudicatorAddr:       getEnvOrDefault("ADJUDICATOR_ADDR", ""),
		AssetHolderAddr:       getEnvOrDefault("ASSET_HOLDER_ADDR", ""),

		// Security
		PrivateKey: getEnvOrDefault("PRIVATE_KEY", "0xdb7dd729a0d151841ca036faf98cc378b539b5f3988a75ce15c283c1192cf21a"),
		JWTSecret:  getEnvOrDefault("JWT_SECRET", "your-jwt-secret"),

		// Fee
		FeeVault: getEnvOrDefault("FEE_VAULT", ""),
		FeeBPS:   getEnvAsIntOrDefault("FEE_BPS", 10),

		// Timeouts
		ChannelTimeout:  getEnvAsInt64OrDefault("CHANNEL_TIMEOUT", 3600),
		ChallengePeriod: getEnvAsInt64OrDefault("CHALLENGE_PERIOD", 300),

		// Logging
		LogLevel: getEnvOrDefault("LOG_LEVEL", "info"),

		// Implementation
		UseRealNitro: getEnvAsBoolOrDefault("USE_REAL_NITRO", false),

		// Environment
		Environment: getEnvOrDefault("ENVIRONMENT", "development"),
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return cfg, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("database URL is required")
	}

	if c.EthRPCURL == "" {
		return fmt.Errorf("Ethereum RPC URL is required")
	}

	if c.PolygonRPCURL == "" {
		return fmt.Errorf("Polygon RPC URL is required")
	}

	if c.PrivateKey == "" {
		return fmt.Errorf("private key is required")
	}

	if !strings.HasPrefix(c.PrivateKey, "0x") {
		return fmt.Errorf("private key must start with 0x")
	}

	if c.FeeBPS < 0 || c.FeeBPS > 1000 {
		return fmt.Errorf("fee BPS must be between 0 and 1000")
	}

	return nil
}

// IsDevelopment returns true if running in development mode
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsProduction returns true if running in production mode
func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}

// getEnvOrDefault gets environment variable or returns default value
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		fmt.Printf("🔍 ENV: %s = %s (from env)\n", key, value)
		return value
	}
	if key == "ETH_RPC_URL" {
		fmt.Printf("🔍 ENV: %s = %s (default)\n", key, defaultValue)
	}
	return defaultValue
}

// getEnvOrPanic gets environment variable or panics
func getEnvOrPanic(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic(fmt.Sprintf("Environment variable %s is required", key))
	}
	return value
}

// getEnvAsIntOrDefault gets environment variable as int or returns default
func getEnvAsIntOrDefault(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}

// getEnvAsInt64OrDefault gets environment variable as int64 or returns default
func getEnvAsInt64OrDefault(key string, defaultValue int64) int64 {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.ParseInt(valueStr, 10, 64)
	if err != nil {
		return defaultValue
	}

	return value
}

// getEnvAsBoolOrDefault gets environment variable as bool or returns default
func getEnvAsBoolOrDefault(key string, defaultValue bool) bool {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}
