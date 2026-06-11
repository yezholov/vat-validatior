CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS vat_audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_vat VARCHAR(20) NOT NULL,
    entity_name TEXT,
    entity_address TEXT,
    is_valid BOOLEAN NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    last_confirmed_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    raw_response JSONB NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_vat_audit_log_full_vat
    ON vat_audit_log (full_vat);

CREATE INDEX IF NOT EXISTS idx_vat_audit_log_full_vat_created_at_desc
    ON vat_audit_log (full_vat, created_at DESC);
