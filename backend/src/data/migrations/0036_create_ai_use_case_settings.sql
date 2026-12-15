CREATE TABLE ai_use_case_settings (
    use_case TEXT PRIMARY KEY,
    model TEXT NOT NULL,
    reasoning TEXT NOT NULL DEFAULT '',
    voice TEXT NOT NULL DEFAULT '',
    response_format TEXT NOT NULL DEFAULT '',
    language_prompt BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
