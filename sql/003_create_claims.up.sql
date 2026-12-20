CREATE TABLE IF NOT EXISTS claims (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    policy_id BIGINT NOT NULL,
    incident_date DATE NOT NULL,
    description TEXT NOT NULL,
    claimed_amount NUMERIC(14, 2) NOT NULL,
    approved_amount NUMERIC(14, 2),
    status TEXT NOT NULL DEFAULT 'submitted',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT claims_policy_id_fkey FOREIGN KEY (policy_id)
        REFERENCES policies (id) ON DELETE RESTRICT,
    CONSTRAINT claims_description_not_empty CHECK (btrim(description) <> ''),
    CONSTRAINT claims_claimed_amount_positive CHECK (claimed_amount > 0),
    CONSTRAINT claims_approved_amount_positive CHECK (approved_amount IS NULL OR approved_amount > 0),
    CONSTRAINT claims_approved_within_claimed CHECK (approved_amount IS NULL OR approved_amount <= claimed_amount),
    CONSTRAINT claims_status_check CHECK (status IN ('submitted', 'under_review', 'approved', 'rejected', 'paid')),
    CONSTRAINT claims_timestamps_check CHECK (updated_at >= created_at)
);

CREATE INDEX IF NOT EXISTS claims_policy_id_idx ON claims (policy_id);
CREATE INDEX IF NOT EXISTS claims_status_idx ON claims (status);

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at := GREATEST(NOW(), NEW.created_at);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS claims_set_updated_at ON claims;
CREATE TRIGGER claims_set_updated_at
    BEFORE UPDATE ON claims
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
