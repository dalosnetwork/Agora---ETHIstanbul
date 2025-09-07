# Agora OTC Smart Contracts

Bu dizin, Yellow ERC-7824 state channel'ları kullanan cross-chain OTC trading platform'unun smart contract'larını içerir.

## Kontratlar

### AgoraOTC.sol
Ana OTC trading kontratı. Deal creation, filling, cancellation ve ERC-7824 settlement işlemlerini yönetir.

**Özellikler:**
- Deal oluşturma (public/private)
- Escrow yönetimi
- Cross-chain settlement
- Fee hesaplama (%0.1)
- Whitelist kontrolü
- Pause/unpause functionality

### OtcApp.sol
Nitro/Nitrolite app pattern implementation. State channel uygulaması mantığını içerir.

**Özellikler:**
- State transition validation
- Turn-based gaming
- Outcome generation
- Channel lifecycle management

### Libraries

- **Types.sol**: Struct definitions ve enum'lar
- **Errors.sol**: Custom error definitions
- **SafeTransferLib.sol**: Güvenli ERC20 transfer library

### Interfaces

- **IERC20.sol**: Standard ERC20 interface
- **IChannelBridge.sol**: ERC-7824 channel bridge
- **IAdjudicator.sol**: ERC-7824 adjudicator interface
- **IAssetHolder.sol**: ERC-7824 asset holder interface
- **IWhitelist.sol**: Whitelist management interface

## Kurulum

### Gereksinimler

- Foundry (forge, cast, anvil)
- Git

### Kurulum Adımları

```bash
# Foundry kurulu değilse
curl -L https://foundry.paradigm.xyz | bash
foundryup

# Dependencies
forge install

# Build
forge build

# Test
forge test

# Test with gas report
forge test --gas-report

# Format code
forge fmt
```

## Deployment

### Environment Setup

Environment variables'ları ayarlayın:

```bash
export PRIVATE_KEY=0x...
export FEE_VAULT=0x...
export FEE_BPS=10
export ETH_RPC_URL=https://...
export POLYGON_RPC_URL=https://...
```

### Deploy to Ethereum

```bash
forge script script/Deploy.s.sol \
    --rpc-url $ETH_RPC_URL \
    --broadcast \
    --verify
```

### Deploy to Polygon

```bash
forge script script/Deploy.s.sol \
    --rpc-url $POLYGON_RPC_URL \
    --broadcast \
    --verify
```

### Configuration

Deploy sonrası configuration:

```bash
export AGORA_OTC_ADDRESS=0x...  # Deployed contract address

forge script script/Configure.s.sol \
    --rpc-url $ETH_RPC_URL \
    --broadcast
```

## Testing

### Unit Tests

```bash
# All tests
forge test

# Specific test
forge test --match-test testCreateDeal

# With verbosity
forge test -vvv

# Gas profiling
forge test --gas-report
```

### Coverage

```bash
forge coverage
```

### Fuzz Testing

```bash
forge test --fuzz-runs 1000
```

## Gas Optimization

Contract'lar gas efficiency için optimize edilmiştir:

- Packed structs
- Efficient storage layout
- Minimal external calls
- Assembly için critical paths
- Batch operations

### Gas Reports

Test sırasında gas kullanımı:

```
createDeal: ~150,000 gas
fillDeal: ~120,000 gas
cancelDeal: ~50,000 gas
settlement: ~200,000 gas
```

## Security

### Güvenlik Özellikleri

- **Reentrancy Protection**: Tüm external call'lar korunmuş
- **Access Control**: Owner-only admin functions
- **Input Validation**: Comprehensive parameter checks
- **Overflow Protection**: Solidity ^0.8.24
- **Pausable**: Emergency stop functionality

### Security Checklist

- [x] Reentrancy guards
- [x] Integer overflow protection
- [x] Access control
- [x] Input validation
- [x] External call safety
- [x] State machine integrity
- [x] Event emission
- [x] Error handling

### Known Issues

1. Cross-chain settlement requires off-chain coordination
2. State channel security depends on Yellow infrastructure
3. No automatic refunds for failed settlements

## Integration

### Backend Integration

Deployment sonrası, address'leri backend environment'ına ekleyin:

```bash
# Ethereum
export AGORA_OTC_ETH=0x...

# Polygon  
export AGORA_OTC_POLYGON=0x...

# OTC App
export OTC_APP_ADDR=0x...
```

### Frontend Integration

ABI files:

```bash
# Contract ABIs
out/AgoraOTC.sol/AgoraOTC.json
out/OtcApp.sol/OtcApp.json
```

### Event Listening

Backend tarafından dinlenmesi gereken events:

```solidity
event DealCreated(...);
event DealFilled(...);
event DealCanceled(...);
event DealSettled(...);
event SettlementRequested(...);
```

## Architecture

```
┌─────────────────┐    ┌─────────────────┐
│   AgoraOTC      │◄──►│   OtcApp        │
│   (Main Logic)  │    │   (State App)   │
└─────────────────┘    └─────────────────┘
         │                       │
         ▼                       ▼
┌─────────────────┐    ┌─────────────────┐
│   Libraries     │    │   Interfaces    │
│   (Types, etc.) │    │   (ERC-7824)    │
└─────────────────┘    └─────────────────┘
```

## License

MIT License
