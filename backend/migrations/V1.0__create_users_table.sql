CREATE TABLE IF NOT EXISTS users (
    user_id UUID PRIMARY KEY,
    username VARCHAR(30) NOT NULL CHECK (btrim(username) <> ''),
    display_name VARCHAR(50),
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    password_hash TEXT,
    google_sub VARCHAR(255) UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- every account can sign in somehow: a password, Google, or both
    CONSTRAINT users_has_credential CHECK (password_hash IS NOT NULL OR google_sub IS NOT NULL)
    );

CREATE UNIQUE INDEX IF NOT EXISTS users_username_lower_key ON users (lower(username));
