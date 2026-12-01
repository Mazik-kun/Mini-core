-- +goose Up
CREATE TABLE rules (
    id UUID PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    enabled BOOLEAN NOT NULL DEFAULT true,
    params JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE af_checks (
    id UUID PRIMARY KEY,
    from_account_id UUID NOT NULL,
    to_account_id UUID NOT NULL,
    amount BIGINT NOT NULL,
    currency VARCHAR(3) NOT NULL,
    verdict VARCHAR(10) NOT NULL,
    triggered_rules TEXT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_af_checks_from ON af_checks(from_account_id, created_at DESC);

CREATE TABLE daily_aggregates (
    account_id UUID NOT NULL,
    day DATE NOT NULL,
    total_amount BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (account_id, day)
);

-- +goose Down
DROP TABLE daily_aggregates;
DROP TABLE af_checks;
DROP TABLE rules;