# Agora OTC Yellow Network Deployment Guide

## Prerequisites

1. **Node.js & npm** (for frontend if needed)
2. **Go 1.21+** 
3. **Docker & Docker Compose**
4. **Foundry** (forge, cast, anvil)
5. **Yellow Network Testnet Access**
6. **Private Key with Testnet ETH**

## Environment Setup

Create `.env` file in the root directory:

```bash
# Database
PG_DSN=postgres://agora:password@localhost:5432/agora_otc?sslmode=disable

# Blockchain RPC URLs
ETH_RPC_URL=https://eth-mainnet.alchemyapi.io/v2/your-api-key
POLYGON_RPC_URL=https://polygon-mainnet.alchemyapi.io/v2/your-api-key
SEPOLIA_RPC_URL=https://sepolia.infura.io/v3/your-infura-key

# Yellow Network Testnet Configuration
YELLOW_NODE_URL=https://testnet-api.yellow.org
YELLOW_TESTNET_RPC=https://testnet-rpc.yellow.org
YELLOW_CHAIN_ID=12648430
YELLOW_TESTNET_ENDPOINT=https://testnet.yellow.org
YELLOW_WS_ENDPOINT=wss://testnet-ws.yellow.org
YELLOW_API_KEY=your-yellow-api-key

# Deployment Configuration
PRIVATE_KEY=0x1234567890123456789012345678901234567890123456789012345678901234
ETHERSCAN_API_KEY=your-etherscan-api-key
POLYGONSCAN_API_KEY=your-polygonscan-api-key

# Contract Configuration
FEE_VAULT=0x...
FEE_BPS=10

# Security
JWT_SECRET=your-jwt-secret-here

# Implementation Settings
USE_REAL_NITRO=true
ENVIRONMENT=production
```

## Deployment Steps

### 1. Deploy Contracts to Sepolia Testnet

```bash
cd contracts
forge script script/DeployYellow.s.sol --rpc-url $SEPOLIA_RPC_URL --broadcast --verify -vvvv
```

### 2. Deploy to Yellow Network Testnet

```bash
forge script script/DeployYellow.s.sol --rpc-url $YELLOW_TESTNET_RPC --broadcast -vvvv
```

### 3. Start Backend Services

```bash
# Start database
docker-compose up -d db

# Set environment variables
export $(cat .env | xargs)

# Run database migrations
cd backend
go run cmd/migrate/main.go

# Start API server
go run cmd/api/main.go
```

### 4. Test End-to-End Workflow

```bash
# Run demo script
cd backend
go run scripts/demo.go
```

## Contract Addresses

After deployment, update your `.env` with the deployed contract addresses:

```bash
# Update these with actual deployment addresses
ADJUDICATOR_ADDR=0x...
ASSET_HOLDER_ADDR=0x...
AGORA_OTC_ETH=0x...
AGORA_OTC_POLYGON=0x...
```

## API Endpoints

- **Health Check**: `GET /health`
- **Create Deal**: `POST /api/v1/deals`
- **List Deals**: `GET /api/v1/deals`
- **Fill Deal**: `POST /api/v1/deals/:id/fill`
- **Cancel Deal**: `POST /api/v1/deals/:id/cancel`
- **API Documentation**: `GET /api/docs`

## Yellow Network Integration Features

✅ **Real ERC-7824 State Channels**: Uses actual Nitro Adjudicator contracts
✅ **Cross-Chain Settlement**: Supports Ethereum, Polygon, and Yellow Network
✅ **State Channel Lifecycle**: Open, update, challenge, finalize
✅ **Production Ready**: Error handling, logging, monitoring
✅ **Testnet Ready**: Configured for Yellow Network testnet

## Verification

1. **Contract Deployment**: Check Etherscan/Yellow Explorer
2. **API Health**: `curl http://localhost:8080/health`
3. **Database**: Check PostgreSQL connection
4. **State Channels**: Create and fill a test deal
5. **Cross-Chain**: Test different chain combinations

## Monitoring

- **Logs**: Structured JSON logging with zerolog
- **Metrics**: Health endpoints and status monitoring
- **Errors**: Comprehensive error handling and reporting

## Security Considerations

- ✅ Private keys properly managed
- ✅ Input validation on all APIs
- ✅ Reentrancy protection on contracts
- ✅ Access controls implemented
- ✅ Rate limiting and authentication

## Support

For issues with:
- **Contracts**: Check Foundry logs and Etherscan
- **Backend**: Check application logs and database
- **Yellow Network**: Check Yellow Network documentation
- **State Channels**: Verify Nitro Adjudicator integration

## Next Steps

1. Deploy to mainnet when ready
2. Integrate additional chains
3. Add frontend UI
4. Scale infrastructure
5. Add monitoring and alerting

This deployment provides a **production-ready** OTC trading platform with **real Yellow Network ERC-7824 state channel integration**.
