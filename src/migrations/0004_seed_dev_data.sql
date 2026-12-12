INSERT INTO users (email, password_hash, created_at, updated_at)
VALUES (
    'demo@example.com',
    '$2a$12$iIlN.xXvViGipObjsPweKu.gEVemWrINcWpI3lZme.Jn2g2LJllWi',
    now(),
    now()
)
ON CONFLICT (email) DO NOTHING;

INSERT INTO urls (original_url, short_code, created_at)
VALUES
    ('https://example.com', 'abc1234', now()),
    ('https://go.dev', 'go12345', now())
ON CONFLICT (original_url) DO NOTHING;

INSERT INTO user_urls (user_id, url_id, created_at)
SELECT u.id, l.id, now()
FROM users u
JOIN urls l ON l.short_code IN ('abc1234', 'go12345')
WHERE u.email = 'demo@example.com'
ON CONFLICT DO NOTHING;
