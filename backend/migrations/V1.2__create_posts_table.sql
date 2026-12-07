CREATE TABLE IF NOT EXISTS posts (
    post_id UUID PRIMARY KEY,
    title VARCHAR(200) NOT NULL CHECK (btrim(title) <> ''),
    content TEXT NOT NULL CHECK (btrim(content) <> ''),
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    topic_id UUID NOT NULL REFERENCES topics(topic_id) ON DELETE RESTRICT,
    created_by UUID NOT NULL REFERENCES users(user_id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS posts_created_by_idx ON posts (created_by);
CREATE INDEX IF NOT EXISTS posts_topic_id_idx ON posts (topic_id);