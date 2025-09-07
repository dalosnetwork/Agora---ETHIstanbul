-- Migration: Initial schema for Agora OTC platform
-- Up migration

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Enum types
CREATE TYPE deal_status AS ENUM ('PENDING', 'FILLED', 'SETTLED', 'CANCELED', 'EXPIRED');
CREATE TYPE visibility AS ENUM ('PUBLIC', 'PRIVATE');

-- Chains table
CREATE TABLE chains (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    chain_id BIGINT NOT NULL UNIQUE,
    rpc_url TEXT NOT NULL,
    contract_address VARCHAR(42) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT true,
    block_time BIGINT NOT NULL DEFAULT 12, -- seconds
    last_block BIGINT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Deals table
CREATE TABLE deals (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    maker VARCHAR(42) NOT NULL,
    base_token VARCHAR(42) NOT NULL,
    base_amount NUMERIC(78, 0) NOT NULL, -- Support up to 256-bit integers
    quote_token VARCHAR(42) NOT NULL,
    quote_amount NUMERIC(78, 0) NOT NULL,
    maker_chain_id BIGINT NOT NULL,
    taker_chain_id BIGINT NOT NULL,
    visibility visibility NOT NULL,
    whitelist JSONB NOT NULL DEFAULT '[]',
    expiry TIMESTAMP WITH TIME ZONE NOT NULL,
    nonce BIGINT NOT NULL,
    status deal_status NOT NULL DEFAULT 'PENDING',
    taker VARCHAR(42),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    filled_at TIMESTAMP WITH TIME ZONE,
    settled_at TIMESTAMP WITH TIME ZONE,
    tx_hash VARCHAR(66),
    block_number BIGINT,
    
    CONSTRAINT deals_maker_chain_id_fkey FOREIGN KEY (maker_chain_id) REFERENCES chains(chain_id),
    CONSTRAINT deals_taker_chain_id_fkey FOREIGN KEY (taker_chain_id) REFERENCES chains(chain_id),
    CONSTRAINT deals_different_chains CHECK (maker_chain_id != taker_chain_id),
    CONSTRAINT deals_positive_amounts CHECK (base_amount > 0 AND quote_amount > 0),
    CONSTRAINT deals_valid_expiry CHECK (expiry > created_at),
    CONSTRAINT deals_filled_consistency CHECK (
        (status = 'FILLED' AND taker IS NOT NULL AND filled_at IS NOT NULL) OR
        (status != 'FILLED' AND (taker IS NULL OR filled_at IS NULL))
    ),
    CONSTRAINT deals_settled_consistency CHECK (
        (status = 'SETTLED' AND settled_at IS NOT NULL) OR
        (status != 'SETTLED' AND settled_at IS NULL)
    )
);

-- Settlements table
CREATE TABLE settlements (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    deal_id UUID NOT NULL REFERENCES deals(id) ON DELETE CASCADE,
    channel_id VARCHAR(66),
    maker VARCHAR(42) NOT NULL,
    taker VARCHAR(42) NOT NULL,
    base_amount NUMERIC(78, 0) NOT NULL,
    quote_amount NUMERIC(78, 0) NOT NULL,
    fee_amount NUMERIC(78, 0) NOT NULL,
    fee_vault VARCHAR(42) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    proof TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    settled_at TIMESTAMP WITH TIME ZONE,
    tx_hash VARCHAR(66),
    error_msg TEXT,
    
    CONSTRAINT settlements_positive_amounts CHECK (
        base_amount > 0 AND quote_amount > 0 AND fee_amount >= 0
    )
);

-- Channel states table
CREATE TABLE channel_states (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    channel_id VARCHAR(66) NOT NULL,
    deal_id UUID NOT NULL REFERENCES deals(id) ON DELETE CASCADE,
    turn_num BIGINT NOT NULL,
    is_final BOOLEAN NOT NULL DEFAULT false,
    challenge_duration BIGINT NOT NULL,
    outcome TEXT,
    app_data TEXT,
    participants JSONB NOT NULL,
    signatures JSONB,
    state_hash VARCHAR(66) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    CONSTRAINT channel_states_positive_turn CHECK (turn_num >= 0),
    CONSTRAINT channel_states_valid_participants CHECK (jsonb_array_length(participants) = 2)
);

-- Event logs table
CREATE TABLE event_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chain_id BIGINT NOT NULL REFERENCES chains(chain_id),
    address VARCHAR(42) NOT NULL,
    topics JSONB NOT NULL,
    data TEXT NOT NULL,
    block_number BIGINT NOT NULL,
    tx_hash VARCHAR(66) NOT NULL,
    tx_index BIGINT NOT NULL,
    log_index BIGINT NOT NULL,
    event_name VARCHAR(100) NOT NULL,
    deal_id UUID REFERENCES deals(id),
    processed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    CONSTRAINT event_logs_unique_log UNIQUE (chain_id, tx_hash, log_index)
);

-- Audit logs table
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_addr VARCHAR(42) NOT NULL,
    action VARCHAR(100) NOT NULL,
    resource VARCHAR(100) NOT NULL,
    details JSONB NOT NULL DEFAULT '{}',
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX idx_deals_maker ON deals(maker);
CREATE INDEX idx_deals_taker ON deals(taker);
CREATE INDEX idx_deals_status ON deals(status);
CREATE INDEX idx_deals_visibility ON deals(visibility);
CREATE INDEX idx_deals_expiry ON deals(expiry);
CREATE INDEX idx_deals_chains ON deals(maker_chain_id, taker_chain_id);
CREATE INDEX idx_deals_created_at ON deals(created_at);
CREATE INDEX idx_deals_status_expiry ON deals(status, expiry);

CREATE INDEX idx_settlements_deal_id ON settlements(deal_id);
CREATE INDEX idx_settlements_channel_id ON settlements(channel_id);
CREATE INDEX idx_settlements_status ON settlements(status);
CREATE INDEX idx_settlements_created_at ON settlements(created_at);

CREATE INDEX idx_channel_states_channel_id ON channel_states(channel_id);
CREATE INDEX idx_channel_states_deal_id ON channel_states(deal_id);
CREATE INDEX idx_channel_states_turn_num ON channel_states(turn_num);
CREATE INDEX idx_channel_states_is_final ON channel_states(is_final);

CREATE INDEX idx_event_logs_chain_id ON event_logs(chain_id);
CREATE INDEX idx_event_logs_address ON event_logs(address);
CREATE INDEX idx_event_logs_block_number ON event_logs(block_number);
CREATE INDEX idx_event_logs_event_name ON event_logs(event_name);
CREATE INDEX idx_event_logs_deal_id ON event_logs(deal_id);
CREATE INDEX idx_event_logs_processed_at ON event_logs(processed_at);

CREATE INDEX idx_audit_logs_user_addr ON audit_logs(user_addr);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);

-- GIN indexes for JSONB columns
CREATE INDEX idx_deals_whitelist_gin ON deals USING GIN(whitelist);
CREATE INDEX idx_channel_states_participants_gin ON channel_states USING GIN(participants);
CREATE INDEX idx_event_logs_topics_gin ON event_logs USING GIN(topics);

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers for updated_at
CREATE TRIGGER update_deals_updated_at BEFORE UPDATE ON deals
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_channel_states_updated_at BEFORE UPDATE ON channel_states
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_chains_updated_at BEFORE UPDATE ON chains
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Views for common queries
CREATE VIEW active_deals AS
SELECT 
    d.*,
    c1.name as maker_chain_name,
    c2.name as taker_chain_name
FROM deals d
JOIN chains c1 ON d.maker_chain_id = c1.chain_id
JOIN chains c2 ON d.taker_chain_id = c2.chain_id
WHERE d.status = 'PENDING' 
  AND d.expiry > NOW();

CREATE VIEW public_deals AS
SELECT * FROM active_deals
WHERE visibility = 'PUBLIC';

-- Insert default chains
INSERT INTO chains (name, chain_id, rpc_url, contract_address, block_time) VALUES
('Ethereum', 1, 'https://eth-mainnet.alchemyapi.io/v2/placeholder', '0x0000000000000000000000000000000000000000', 12),
('Polygon', 137, 'https://polygon-mainnet.alchemyapi.io/v2/placeholder', '0x0000000000000000000000000000000000000000', 2),
('Goerli', 5, 'https://eth-goerli.alchemyapi.io/v2/placeholder', '0x0000000000000000000000000000000000000000', 12),
('Mumbai', 80001, 'https://polygon-mumbai.alchemyapi.io/v2/placeholder', '0x0000000000000000000000000000000000000000', 2);

-- Grant permissions (adjust as needed for your setup)
-- These would typically be set up by your DBA
-- GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO agora_app;
-- GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO agora_app;
