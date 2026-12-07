-- OFFSET with index: separate effect of adding index from changing pagination.
EXPLAIN (ANALYZE,BUFFERS)
SELECT id,title,content,created_at,updated_at FROM notes
ORDER BY created_at DESC,id DESC OFFSET 90000 LIMIT 50;
-- Capture the SAME page boundary once, outside EXPLAIN of keyset itself.
SELECT created_at AS anchor_time,id AS anchor_id FROM notes
ORDER BY created_at DESC,id DESC OFFSET 89999 LIMIT 1
\gset
EXPLAIN (ANALYZE,BUFFERS)
SELECT id,title,content,created_at,updated_at FROM notes
WHERE (created_at,id)<(:'anchor_time'::timestamptz,:'anchor_id'::bigint)
ORDER BY created_at DESC,id DESC LIMIT 50;
EXPLAIN (ANALYZE,BUFFERS)
SELECT id,title,content,created_at,updated_at FROM notes
WHERE to_tsvector('simple',title) @@ plainto_tsquery('simple','redis')
ORDER BY id LIMIT 50;
EXPLAIN (ANALYZE,BUFFERS)
SELECT id,title,content,created_at,updated_at FROM notes
WHERE id=ANY(ARRAY[1,2,3,4,5]::bigint[]) ORDER BY id;
