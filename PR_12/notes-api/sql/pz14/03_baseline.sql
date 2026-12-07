-- Run BEFORE adding lab indexes, on the seeded dedicated DB.
SELECT indexname,indexdef FROM pg_indexes WHERE tablename='notes';
EXPLAIN (ANALYZE,BUFFERS)
SELECT id,title,content,created_at,updated_at FROM notes
ORDER BY created_at DESC,id DESC OFFSET 90000 LIMIT 50;
EXPLAIN (ANALYZE,BUFFERS)
SELECT id,title,content,created_at,updated_at FROM notes
WHERE to_tsvector('simple',title) @@ plainto_tsquery('simple','redis')
ORDER BY id LIMIT 50;
