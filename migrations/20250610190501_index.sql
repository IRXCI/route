-- +goose Up
-- +goose StatementBegin
-- Основные индексы для таблицы orders
CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_user_status ON orders(user_id, status) 
    WHERE status IN ('expected', 'accepted');

-- Индексы для истории заказов
CREATE INDEX IF NOT EXISTS idx_order_history_order_created ON order_history(order_id, created_at);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_order_history_order_created;
DROP INDEX IF EXISTS idx_orders_user_status;
DROP INDEX IF EXISTS idx_orders_status;
DROP INDEX IF EXISTS idx_orders_user_id;
-- +goose StatementEnd