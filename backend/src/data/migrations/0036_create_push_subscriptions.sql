CREATE TABLE push_subscriptions (
    endpoint TEXT PRIMARY KEY CHECK (octet_length(endpoint) <= 2048),
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    p256dh TEXT NOT NULL,
    auth TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_test_at TIMESTAMPTZ
);

CREATE INDEX push_subscriptions_user_id ON push_subscriptions(user_id);
