-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS products(
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    prince_in_centers INTEGER NOT NULL CHECK (price_in_centers > 0),
    quantity INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPZ NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS products; 
-- +goose StatementEnd
