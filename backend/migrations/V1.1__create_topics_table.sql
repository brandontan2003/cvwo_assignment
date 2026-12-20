CREATE TABLE IF NOT EXISTS topics (
    topic_id UUID PRIMARY KEY,
    title VARCHAR(50) NOT NULL CHECK (btrim(title) <> ''),
    description TEXT,
    created_by UUID NOT NULL REFERENCES users(user_id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS topics_title_lower_key ON topics (lower(title));
CREATE INDEX IF NOT EXISTS topics_created_by_idx ON topics (created_by);