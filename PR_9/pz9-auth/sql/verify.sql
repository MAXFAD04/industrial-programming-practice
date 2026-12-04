SELECT current_database(), current_user;
SELECT id,email,created_at,updated_at,
       length(password_hash) AS hash_length,
       left(password_hash,4) AS hash_format,
       substring(password_hash FROM 5 FOR 2) AS cost
FROM public.users ORDER BY id;
-- Do not output full password hashes in reports or logs.
