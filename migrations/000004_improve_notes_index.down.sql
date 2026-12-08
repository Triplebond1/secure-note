DROP INDEX IF EXISTS idx_notes_user_created;

CREATE INDEX idx_notes_user_id
ON notes(user_id);