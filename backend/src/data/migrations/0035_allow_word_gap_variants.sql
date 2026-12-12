ALTER TABLE word_gaps
    DROP CONSTRAINT word_gaps_pkey,
    ADD PRIMARY KEY (word_id, translation_word_id, sentence);

CREATE INDEX IF NOT EXISTS exercises_gap_history
    ON exercises (user_id, (gap_state->>'language'), (gap_state->>'answer'), created_at DESC)
    WHERE gap_state IS NOT NULL;
