-- Educational small lab: regular CREATE INDEX, not concurrent production migration.
CREATE INDEX IF NOT EXISTS idx_notes_created_id ON notes(created_at DESC,id DESC);
CREATE INDEX IF NOT EXISTS idx_notes_title_fts ON notes USING GIN(to_tsvector('simple',title));
ANALYZE notes;
