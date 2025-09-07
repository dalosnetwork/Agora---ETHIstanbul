# Agora OTC Backend

Yellow ERC-7824 state channel'ları kullanarak cross-chain OTC trading backend servisi.

## Özellikler

- **Cross-Chain OTC Trading**: Farklı blockchain'ler arası token takası
- **Yellow Network Integration**: ERC-7824 state channel'lar ile off-chain settlement  
- **RESTful API**: Deal oluşturma, doldurma ve settlement işlemleri
- **PostgreSQL Database**: Deal ve settlement verilerinin persistent storage'ı
- **Background Workers**: Asenkron settlement işlemi
- **Health Monitoring**: Sistem durumu kontrolü ve metrics

## Mimari

```
┌─────────────────┐    ┌─────────────────┐
│   REST API      │    │  Settlement     │
│   (Gin Router)  │    │  Worker Pool    │
└─────────────────┘    └─────────────────┘
         │                       │
         ▼                       ▼
┌─────────────────┐    ┌─────────────────┐
│  Deal Service   │    │ Yellow Channel  │
│  Settlement     │◄──►│ Client          │
│  Service        │    │ (ERC-7824)      │
└─────────────────┘    └─────────────────┘
         │                       │
         ▼                       ▼
┌─────────────────┐    ┌─────────────────┐
│  PostgreSQL     │    │  Ethereum       │
│  Database       │    │  Polygon        │
└─────────────────┘    └─────────────────┘
```

## Kurulum

### Gereksinimler

- Go 1.22+
- PostgreSQL 15+
- Docker & Docker Compose (opsiyonel)

### Lokal Development

1. **Environment Setup**
```bash
cp env.template .env
# .env dosyasını doldurun
```

2. **Database Setup**
```bash
# PostgreSQL başlatın
docker run -d \
  --name agora-postgres \
  -e POSTGRES_DB=agora_otc \
  -e POSTGRES_USER=agora \
  -e POSTGRES_PASSWORD=password \
  -p 5432:5432 \
  postgres:15-alpine
```

3. **Dependencies**
```bash
go mod download
```

4. **Run Migrations**
```bash
go run cmd/api/main.go
# Otomatik migration çalışır
```

5. **Start Server**
```bash
go run cmd/api/main.go
```

### Docker ile Çalıştırma

```bash
# Backend dizininde
docker-compose up -d

# Logları izleyin
docker-compose logs -f api
```

## Configuration

Environment variables (`.env` dosyası):

```bash
# Database
PG_DSN=postgres://agora:password@localhost:5432/agora_otc?sslmode=disable

# RPC URLs
ETH_RPC_URL=https://eth-mainnet.alchemyapi.io/v2/your-api-key
POLYGON_RPC_URL=https://polygon-mainnet.alchemyapi.io/v2/your-api-key

# Yellow Network
YELLOW_NODE_URL=https://clearingnode.yellow.org
YELLOW_API_KEY=your-yellow-api-key
ADJUDICATOR_ADDR=0x...
ASSET_HOLDER_ADDR=0x...

# Contract Addresses (deploy sonrası doldurun)
AGORA_OTC_ETH=0x...
AGORA_OTC_POLYGON=0x...
OTC_APP_ADDR=0x...

# Security
PRIVATE_KEY=0x...
JWT_SECRET=your-jwt-secret

# Fee Configuration
FEE_VAULT=0x...
FEE_BPS=10

# API
API_PORT=8080
API_HOST=0.0.0.0

# Logging
LOG_LEVEL=info
ENVIRONMENT=development
```

## API Kullanımı

### Authentication

API, Ethereum address tabanlı authentication kullanır:

```bash
curl -H "X-User-Address: 0x742d35Cc6634C0532925a3b8D50e5cEE55A97b2F" \
     http://localhost:8080/api/v1/deals
```

### Örnek Workflow

1. **Health Check**
```bash
curl http://localhost:8080/health
```

2. **Deal Oluştur**
```bash
curl -X POST http://localhost:8080/api/v1/deals \
  -H "Content-Type: application/json" \
  -H "X-User-Address: 0x1234...5678" \
  -d '{
    "base_token": "0x7ceB23fD6bC0adD59E62ac25578270cFf1b9f619",
    "base_amount": "1000000000000000000",
    "quote_token": "0x6B175474E89094C44Da98b954EedeAC495271d0F",
    "quote_amount": "4000000000000000000000",
    "maker_chain_id": 137,
    "taker_chain_id": 1,
    "visibility": "PUBLIC",
    "expiry_hours": 24
  }'
```

3. **Dealları Listele**
```bash
curl "http://localhost:8080/api/v1/deals?visibility=PUBLIC&status=PENDING"
```

4. **Deal Doldur**
```bash
curl -X POST http://localhost:8080/api/v1/deals/{DEAL_ID}/fill \
  -H "Content-Type: application/json" \
  -H "X-User-Address: 0x9876...4321" \
  -d '{
    "taker_address": "0x9876...4321",
    "quote_proof": "0x..."
  }'
```

5. **Settlement Durumu**
```bash
curl http://localhost:8080/api/v1/settlements/deal/{DEAL_ID}
```

## Development

### Testing

```bash
# Unit testler
go test ./...

# Integration testler
go test -tags=integration ./...

# Test coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Code Quality

```bash
# Linting
golangci-lint run

# Format
go fmt ./...

# Vet
go vet ./...
```

### Database Migrations

Yeni migration oluşturmak için:

```bash
# Migration dosyası oluşturun
touch migrations/002_add_new_table.sql
```

Migration formatı:
```sql
-- Up migration
CREATE TABLE new_table (...);

-- Down migration (opsiyonel yorum)
-- DROP TABLE new_table;
```

## Architecture Details

### Services Layer

- **DealService**: Deal lifecycle management
- **SettlementService**: Cross-chain settlement orchestration

### Repository Layer

- **DealRepository**: Deal CRUD operations
- **SettlementRepository**: Settlement data management
- **ChannelStateRepository**: State channel data

### Yellow Integration

- **ChannelClient**: Yellow network communication
- **SettlementWorker**: Background settlement processing

### Workers

Settlement worker pool:
- 5 concurrent workers
- Job queue with priorities
- Retry mechanism with exponential backoff
- Health monitoring

## Monitoring

### Health Endpoints

```bash
# API health
curl http://localhost:8080/health

# Database health
curl http://localhost:8080/api/v1/health/db
```

### Metrics

Prometheus metrics endpoint:
```bash
curl http://localhost:8080/metrics
```

Available metrics:
- `api_requests_total`
- `api_request_duration_seconds`
- `deals_created_total`
- `settlements_processed_total`
- `worker_queue_size`

### Logging

Structured logging with zerolog:

```json
{
  "level": "info",
  "time": "2024-01-15T10:30:00Z",
  "msg": "Deal created successfully",
  "deal_id": "123e4567-e89b-12d3-a456-426614174000",
  "maker": "0x1234...5678"
}
```

## Deployment

### Docker Build

```bash
docker build -f deploy/Dockerfile -t agora-otc-backend .
```

### Production Checklist

- [ ] Environment variables ayarlandı
- [ ] Database migrations çalıştırıldı
- [ ] Contract'lar deploy edildi
- [ ] Yellow Network credentials ayarlandı
- [ ] Monitoring setup yapıldı
- [ ] SSL certificates kuruldu
- [ ] Load balancer yapılandırıldı

### Scaling

Horizontal scaling için:
1. Multiple backend instances
2. Shared PostgreSQL
3. Redis for session storage
4. Load balancer with sticky sessions

## Troubleshooting

### Common Issues

**Database Connection Error**
```
failed to connect to database: connection refused
```
Solution: PostgreSQL servisinin çalıştığından emin olun

**Yellow Network Timeout**
```
failed to submit state update: context deadline exceeded
```
Solution: Yellow node URL ve credentials'ları kontrol edin

**Settlement Failed**
```
settlement job failed: invalid state transition
```
Solution: Deal statusunu ve channel state'ini kontrol edin

### Debug Mode

```bash
LOG_LEVEL=debug go run cmd/api/main.go
```

### Database Debug

```bash
# Connection test
psql $PG_DSN -c "SELECT 1"

# Check tables
psql $PG_DSN -c "\dt"

# Check deal counts
psql $PG_DSN -c "SELECT status, COUNT(*) FROM deals GROUP BY status"
```

## Contributing

1. Fork the repository
2. Create feature branch
3. Write tests
4. Run quality checks
5. Submit pull request

### Code Style

- Follow Go conventions
- Use meaningful variable names
- Add comments for complex logic
- Write comprehensive tests
- Update documentation

## License

MIT License
