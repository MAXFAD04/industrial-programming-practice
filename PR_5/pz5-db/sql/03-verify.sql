SELECT current_database(), current_user;
SELECT id, title, done, created_at FROM public.tasks ORDER BY id;
SELECT done, count(*) FROM public.tasks GROUP BY done ORDER BY done;
