-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS order_statuses (
    name VARCHAR(50) NOT NULL UNIQUE
);

INSERT INTO order_statuses (name) VALUES 
    ('expected'),
    ('accepted'),
    ('returned'),
    ('deleted')
ON CONFLICT (name) DO NOTHING;


CREATE TABLE IF NOT EXISTS orders (
    order_id BIGINT PRIMARY KEY NOT NULL,
    user_id BIGINT NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    status VARCHAR(50) NOT NULL REFERENCES order_statuses(name),
    package VARCHAR(50),
    weight DECIMAL(12, 8),
    price DECIMAL(12, 8),
    issued_at TIMESTAMP,
    returned_at TIMESTAMP,
    courier_id VARCHAR(100),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS order_history (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(order_id),
    status VARCHAR(50) NOT NULL REFERENCES order_statuses(name),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS order_history;
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS order_statuses;
-- +goose StatementEnd