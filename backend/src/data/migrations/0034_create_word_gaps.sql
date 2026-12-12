CREATE TABLE IF NOT EXISTS word_gaps (
    word_id UUID NOT NULL REFERENCES words(id) ON DELETE CASCADE,
    translation_word_id UUID NOT NULL REFERENCES words(id) ON DELETE CASCADE,
    model TEXT NOT NULL,
    sentence TEXT NOT NULL,
    distractors JSONB NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (word_id, translation_word_id)
);

ALTER TABLE exercises ADD COLUMN IF NOT EXISTS gap_state JSONB;
