-- +goose Up
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE
        CHECK (char_length(username) BETWEEN 3 AND 15),
    email TEXT NOT NULL UNIQUE
        CHECK (email ~ '^[^[:space:]@]+@[^[:space:]@]+\.[^[:space:]@]+$'),
    password TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('ROLE_USER','ROLE_ADMIN')),
    state TEXT NOT NULL DEFAULT 'ACTIVE' CHECK (state IN ('ACTIVE','INACTIVE','BANNED')),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ
);

-- +goose Down
DROP TABLE users;