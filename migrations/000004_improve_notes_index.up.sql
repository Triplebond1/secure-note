DROP INDEX IF EXISTS idx_notes_user_id;

CREATE INDEX idx_notes_user_created
ON notes(user_id, created_at DESC);