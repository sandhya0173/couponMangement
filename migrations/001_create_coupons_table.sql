-- Coupon Management Database Schema
-- PostgreSQL

-- Create coupons table
CREATE TABLE IF NOT EXISTS coupons (
    id VARCHAR(36) PRIMARY KEY,
    type VARCHAR(50) NOT NULL,
    details JSONB NOT NULL,
    description TEXT,
    expiration_date TIMESTAMP,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_coupons_type ON coupons(type);
CREATE INDEX IF NOT EXISTS idx_coupons_is_active ON coupons(is_active);
CREATE INDEX IF NOT EXISTS idx_coupons_expiration ON coupons(expiration_date);

-- Example: Create a GIN index on details for JSONB queries (optional)
-- CREATE INDEX IF NOT EXISTS idx_coupons_details ON coupons USING GIN (details);

-- Comments
COMMENT ON TABLE coupons IS 'Stores all coupon definitions';
COMMENT ON COLUMN coupons.id IS 'UUID for the coupon';
COMMENT ON COLUMN coupons.type IS 'Type of coupon: cart-wise, product-wise, bxgy';
COMMENT ON COLUMN coupons.details IS 'JSONB containing coupon-specific details';
COMMENT ON COLUMN coupons.description IS 'Human-readable description of the coupon';
COMMENT ON COLUMN coupons.expiration_date IS 'When the coupon expires (NULL = no expiration)';
COMMENT ON COLUMN coupons.is_active IS 'Whether the coupon is currently active';
