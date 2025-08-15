-- Event Store Tables

CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY,
    aggregate_id VARCHAR(255) NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    version BIGINT NOT NULL,
    data JSONB NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_events_aggregate_id ON events(aggregate_id);
CREATE INDEX idx_events_aggregate_version ON events(aggregate_id, version);
CREATE INDEX idx_events_timestamp ON events(timestamp);
CREATE INDEX idx_events_event_type ON events(event_type);

-- Ensure unique version per aggregate
CREATE UNIQUE INDEX idx_events_aggregate_version_unique ON events(aggregate_id, version);

-- Snapshots for aggregate state optimization
CREATE TABLE IF NOT EXISTS snapshots (
    aggregate_id VARCHAR(255) PRIMARY KEY,
    version BIGINT NOT NULL,
    data JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Read Model Tables for Query Optimization

-- Accounts Read Model
CREATE TABLE IF NOT EXISTS accounts_read_model (
    account_number VARCHAR(255) PRIMARY KEY,
    cash_balance DECIMAL(20,2) NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL
);

-- Account Holdings Read Model
CREATE TABLE IF NOT EXISTS account_holdings_read_model (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_number VARCHAR(255) NOT NULL,
    symbol VARCHAR(50) NOT NULL,
    quantity BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(account_number, symbol)
);

CREATE INDEX idx_holdings_account_number ON account_holdings_read_model(account_number);

-- Account Margins Read Model
CREATE TABLE IF NOT EXISTS account_margins_read_model (
    id UUID PRIMARY KEY,
    account_number VARCHAR(255) NOT NULL,
    order_id VARCHAR(255) NOT NULL,
    symbol VARCHAR(50) NOT NULL,
    amount DECIMAL(20,2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL
);

CREATE INDEX idx_margins_account_number ON account_margins_read_model(account_number);
CREATE INDEX idx_margins_order_id ON account_margins_read_model(order_id);
CREATE UNIQUE INDEX idx_margins_order_unique ON account_margins_read_model(order_id);

-- Account Reserved Stock Read Model
CREATE TABLE IF NOT EXISTS account_reserved_stock_read_model (
    id UUID PRIMARY KEY,
    account_number VARCHAR(255) NOT NULL,
    order_id VARCHAR(255) NOT NULL,
    symbol VARCHAR(50) NOT NULL,
    quantity BIGINT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL
);

CREATE INDEX idx_reserved_stock_account_number ON account_reserved_stock_read_model(account_number);
CREATE INDEX idx_reserved_stock_order_id ON account_reserved_stock_read_model(order_id);
CREATE UNIQUE INDEX idx_reserved_stock_order_unique ON account_reserved_stock_read_model(order_id);

-- Orders Read Model
CREATE TABLE IF NOT EXISTS orders_read_model (
    id VARCHAR(255) PRIMARY KEY,
    account_number VARCHAR(255) NOT NULL,
    symbol VARCHAR(50) NOT NULL,
    order_type VARCHAR(10) NOT NULL CHECK (order_type IN ('BUY', 'SELL')),
    quantity BIGINT NOT NULL,
    price DECIMAL(20,2) NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('PENDING', 'PARTIAL', 'COMPLETED', 'CANCELLED')),
    filled_qty BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL
);

CREATE INDEX idx_orders_account_number ON orders_read_model(account_number);
CREATE INDEX idx_orders_symbol ON orders_read_model(symbol);
CREATE INDEX idx_orders_status ON orders_read_model(status);
CREATE INDEX idx_orders_created_at ON orders_read_model(created_at);

-- Executions Read Model
CREATE TABLE IF NOT EXISTS executions_read_model (
    id VARCHAR(255) PRIMARY KEY,
    order_id VARCHAR(255) NOT NULL,
    quantity BIGINT NOT NULL,
    price DECIMAL(20,2) NOT NULL,
    amount DECIMAL(20,2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL
);

CREATE INDEX idx_executions_order_id ON executions_read_model(order_id);
CREATE INDEX idx_executions_created_at ON executions_read_model(created_at);

-- Foreign key constraints for read models
ALTER TABLE account_holdings_read_model 
ADD CONSTRAINT fk_holdings_account 
FOREIGN KEY (account_number) REFERENCES accounts_read_model(account_number);

ALTER TABLE account_margins_read_model 
ADD CONSTRAINT fk_margins_account 
FOREIGN KEY (account_number) REFERENCES accounts_read_model(account_number);

ALTER TABLE account_reserved_stock_read_model 
ADD CONSTRAINT fk_reserved_stock_account 
FOREIGN KEY (account_number) REFERENCES accounts_read_model(account_number);

ALTER TABLE orders_read_model 
ADD CONSTRAINT fk_orders_account 
FOREIGN KEY (account_number) REFERENCES accounts_read_model(account_number);

ALTER TABLE executions_read_model 
ADD CONSTRAINT fk_executions_order 
FOREIGN KEY (order_id) REFERENCES orders_read_model(id);

-- Trigger to automatically update updated_at timestamps
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_accounts_updated_at 
    BEFORE UPDATE ON accounts_read_model 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_holdings_updated_at 
    BEFORE UPDATE ON account_holdings_read_model 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_orders_updated_at 
    BEFORE UPDATE ON orders_read_model 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();