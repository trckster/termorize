CREATE TABLE pwa_installs (
    id UUID PRIMARY KEY,
    platform TEXT NOT NULL CHECK (platform IN ('iphone', 'android')),
    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
