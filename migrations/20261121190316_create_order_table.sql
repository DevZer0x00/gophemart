-- +goose Up
CREATE TYPE order_status AS ENUM('NEW', 'INVALID', 'PROCESSING', 'PROCESSED');

CREATE TABLE orders (
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    number varchar(255) PRIMARY KEY,
    status order_status NOT NULL,
    accrual numeric(12, 2) NOT NULL DEFAULT 0,
    created_at timestamp(0) with time zone not null,
    updated_at timestamp(0) with time zone not null
);

-- +goose Down
DROP TABLE orders;
DROP TYPE order_status;
