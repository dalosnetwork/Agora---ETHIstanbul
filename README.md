# Agora - Cross-Chain OTC Trading Platform

🚀 **Production-ready cross-chain OTC trading platform built with Yellow Network's ERC-7824 state channels**

## 🌟 Features

### 🏗️ **Smart Contracts (Solidity)**
- **YellowOTC.sol** - Production-grade OTC trading contract
- **TestToken.sol** - Custom ERC20 tokens (WETH, DAI, USDC)
- **ERC-7824 Integration** - Nitrolite state channels for cross-chain settlement
- **Security** - ReentrancyGuard, AccessControl, comprehensive testing

### 🚀 **Backend (Go)**
- **Real Blockchain Integration** - Sepolia & Polygon Amoy testnets
- **Yellow Network ERC-7824** - WebSocket Nitrolite RPC protocol
- **Cross-Chain Synchronization** - Automatic deal mirroring across chains
- **Production Architecture** - PostgreSQL, REST API, comprehensive logging
- **Robust Error Handling** - Nonce management, gas optimization, fallback mechanisms

### ⚛️ **Frontend (React)**
- **MetaMask Integration** - Wallet connection and transaction signing
- **Cross-Chain Trading** - Seamless network switching (Sepolia ↔ Amoy)
- **Real-Time Updates** - Deal creation, filling, and settlement tracking
- **Modern UI** - Responsive design with Ethers.js v6

### 🌉 **Yellow Network Integration**
- **ERC-7824 State Channels** - Real Nitrolite WebSocket protocol
- **Authentication Flow** - Secure broker communication
- **Application Sessions** - OTC trading state channels
- **Cross-Chain Messaging** - Deal synchronization via Yellow Network

## 🛠️ **Tech Stack**

- **Blockchain**: Solidity, Foundry, OpenZeppelin
- **Backend**: Go, Gin, PostgreSQL, go-ethereum, WebSocket
- **Frontend**: React, Vite, Ethers.js v6, MetaMask
- **Infrastructure**: Yellow Network, ERC-7824, Docker
- **Networks**: Ethereum Sepolia, Polygon Amoy

## 🚀 **Quick Start**

### Prerequisites
- Go 1.21+
- Node.js 18+
- Foundry
- PostgreSQL
- MetaMask wallet

### 1. Clone Repository
```bash
git clone git@github.com:dalosnetwork/Agora---ETHIstanbul.git
cd Agora---ETHIstanbul
```

### 2. Setup Environment
```bash
cp .env.template .env
# Edit .env with your values
```

### 3. Deploy Contracts
```bash
cd contracts
forge install
forge build
forge script script/Deploy.s.sol --rpc-url <RPC_URL> --private-key <PRIVATE_KEY> --broadcast
```

### 4. Start Backend
```bash
cd backend
go mod tidy
go run cmd/api/main.go
```

### 5. Start Frontend
```bash
cd cross-chain-otc
npm install
npm run dev
```

## 📋 **Environment Variables**

See `.env.template` for all required environment variables:

### Core Configuration
- `ETH_RPC_URL` - Ethereum Sepolia RPC endpoint
- `POLYGON_RPC_URL` - Polygon Amoy RPC endpoint  
- `PRIVATE_KEY` - Your wallet private key (0x prefixed)
- `PG_DSN` - PostgreSQL connection string

### Contract Addresses
- `SEPOLIA_YELLOW_OTC` - YellowOTC contract on Sepolia
- `AMOY_YELLOW_OTC` - YellowOTC contract on Amoy
- Token addresses for WETH, DAI, USDC on both networks

### Yellow Network
- `YELLOW_NODE_URL` - Yellow Network API endpoint
- `YELLOW_WS_ENDPOINT` - WebSocket endpoint for ERC-7824
- `YELLOW_API_KEY` - Your Yellow Network API key

## 🔄 **Cross-Chain Trading Flow**

1. **Deal Creation** (Sepolia)
   - User creates OTC deal with WETH
   - Backend creates ERC-7824 state channel via Yellow Network
   - Deal automatically mirrored on Amoy with mapped token addresses

2. **Cross-Chain Sync**
   - Yellow Network WebSocket protocol synchronizes deal state
   - Authentication flow with Nitrolite broker
   - Application session created for OTC trading

3. **Deal Filling** (Amoy)
   - Taker fills deal with DAI on Amoy
   - State channel updates propagated via Yellow Network
   - Cross-chain settlement triggered

4. **Settlement**
   - Maker receives DAI on Amoy
   - Taker receives WETH on Sepolia
   - State channel closed with final allocations

## 🏗️ **Architecture**

```
┌─────────────────┐    ┌─────────────────┐
│   Sepolia       │    │     Amoy        │
│   (Maker)       │    │   (Taker)       │
│                 │    │                 │
│  ┌─────────────┐│    │┌─────────────┐  │
│  │ YellowOTC   ││    ││ YellowOTC   │  │
│  │ Contract    ││    ││ Contract    │  │
│  └─────────────┘│    │└─────────────┘  │
└─────────────────┘    └─────────────────┘
         │                       │
         └───────────┬───────────┘
                     │
         ┌─────────────────┐
         │ Yellow Network  │
         │ ERC-7824        │
         │ State Channels  │
         └─────────────────┘
                     │
         ┌─────────────────┐
         │   Backend       │
         │   (Go API)      │
         └─────────────────┘
                     │
         ┌─────────────────┐
         │   Frontend      │
         │   (React)       │
         └─────────────────┘
```

## 🧪 **Testing**

### Smart Contracts
```bash
cd contracts
forge test
```

### Backend
```bash
cd backend
go test ./...
```

### Integration Testing
```bash
# Test cross-chain deal creation and filling
npm run test:integration
```

## 📚 **Documentation**

- **ERC-7824 Spec**: [erc7824.org](https://erc7824.org)
- **Yellow Network**: [yellow.org](https://yellow.org)
- **Foundry**: [book.getfoundry.sh](https://book.getfoundry.sh)
- **Go Ethereum**: [geth.ethereum.org](https://geth.ethereum.org)

## 🤝 **Contributing**

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 **License**

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🏆 **Built for ETH Istanbul**

This project was built for the ETH Istanbul hackathon, showcasing:
- **Cross-chain interoperability** via Yellow Network
- **ERC-7824 state channels** for scalable settlement
- **Production-ready architecture** with comprehensive testing
- **Real-world usability** with MetaMask integration

## 🔗 **Links**

- **Demo**: [Coming Soon]
- **Yellow Network**: [yellow.org](https://yellow.org)
- **ERC-7824**: [erc7824.org](https://erc7824.org)
- **Team**: [Dalos Network](https://dalosnetwork.com)

---

**Made with ❤️ for ETH Istanbul 2024**