CREATE TABLE IF NOT EXISTS user_urls (
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    url_id     BIGINT NOT NULL REFERENCES urls(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_user_urls_user_created
    ON user_urls (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_user_urls_url
    ON user_urls (url_id);

CREATE UNIQUE INDEX IF NOT EXISTS user_urls_active_unique
    ON user_urls (user_id, url_id)
    WHERE deleted_at IS NULL;
