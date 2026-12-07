-- Dedicated lab DB only. Does NOT delete existing notes; requires empty table.
DO $$ BEGIN
  IF EXISTS (SELECT 1 FROM notes LIMIT 1) THEN
    RAISE EXCEPTION 'Seed requires empty notes; use a fresh dedicated lab database';
  END IF;
END $$;
INSERT INTO notes(title,content,created_at)
SELECT CASE WHEN g % 1000=0 THEN 'redis note '||g ELSE 'ordinary note '||g END,
       repeat('content ',20),
       timestamptz '2025-01-01 00:00:00+00' + g*interval '1 second'
FROM generate_series(1,120000) AS g;
ANALYZE notes;
