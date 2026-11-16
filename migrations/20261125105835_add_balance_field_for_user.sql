-- +goose Up
ALTER TABLE users ADD COLUMN balance numeric(12, 2) NOT NULL DEFAULT 0,
    ADD COLUMN withdrawn numeric(12, 2) NOT NULL DEFAULT 0,
    ADD COLUMN updated_at timestamp(0) with time zone not null DEFAULT CURRENT_TIMESTAMP;

-- +goose Down
ALTER TABLE users DROP COLUMN balance, DROP COLUMN withdrawn, DROP COLUMN updated_at;
