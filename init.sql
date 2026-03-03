CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE TABLE IF NOT EXISTS alerts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL,
    member_id UUID NOT NULL,
    app_domain VARCHAR(255) NOT NULL,
    detection_types JSONB NOT NULL,
    confidence_scores JSONB NOT NULL,
    action_taken VARCHAR(50) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'open',
    feedback JSONB,
    justification_text TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_alerts_org_created_id ON alerts (org_id, created_at DESC, id);