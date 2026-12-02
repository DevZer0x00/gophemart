-- +goose Up
CREATE TABLE order_withdraw
(
    user_id    bigint                      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    number     varchar(255) PRIMARY KEY,
    sum        numeric(12, 2)              NOT NULL DEFAULT 0,
    created_at timestamp(0) with time zone not null
);

-- +goose Down
DROP TABLE order_withdraw;
