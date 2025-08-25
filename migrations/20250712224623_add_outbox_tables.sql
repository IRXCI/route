-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS outbox_statuses (
    name VARCHAR(50) NOT NULL UNIQUE
);

INSERT INTO outbox_statuses (name) VALUES 
    ('CREATED'),
    ('PROCESSING'),
    ('COMPLETED'),
    ('FAILED')
ON CONFLICT (name) DO NOTHING;

CREATE TABLE IF NOT EXISTS outbox (
    id UUID PRIMARY KEY,
    payload JSONB NOT NULL,
    status VARCHAR(50) NOT NULL REFERENCES outbox_statuses(name) DEFAULT 'CREATED',
    error TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    sent_at TIMESTAMP,
    attempts INT NOT NULL DEFAULT 0,
    last_attempt_at TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_outbox_status_created_at ON outbox (status, created_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_outbox_status_created_at;
DROP TABLE IF EXISTS outbox;
DROP TABLE IF EXISTS outbox_statuses;
-- +goose StatementEnd 