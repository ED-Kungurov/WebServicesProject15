CREATE TABLE IF NOT EXISTS policies (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    policy_number TEXT NOT NULL,
    type TEXT NOT NULL,
    coverage_limit NUMERIC(14, 2) NOT NULL,
    deductible NUMERIC(14, 2) NOT NULL DEFAULT 0,
    valid_from DATE NOT NULL,
    valid_to DATE NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',

    CONSTRAINT policies_user_id_fkey FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT policies_policy_number_key UNIQUE (policy_number),
    CONSTRAINT policies_policy_number_not_empty CHECK (btrim(policy_number) <> ''),
    CONSTRAINT policies_type_check CHECK (type IN ('auto', 'health', 'property')),
    CONSTRAINT policies_coverage_limit_positive CHECK (coverage_limit > 0),
    CONSTRAINT policies_deductible_non_negative CHECK (deductible >= 0),
    CONSTRAINT policies_deductible_within_limit CHECK (deductible <= coverage_limit),
    CONSTRAINT policies_valid_dates_check CHECK (valid_to >= valid_from),
    CONSTRAINT policies_status_check CHECK (status IN ('active', 'expired', 'cancelled'))
);

CREATE INDEX IF NOT EXISTS policies_user_id_idx ON policies (user_id);
CREATE INDEX IF NOT EXISTS policies_status_idx ON policies (status);
