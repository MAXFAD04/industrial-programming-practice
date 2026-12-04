INSERT INTO public.tasks (title) VALUES ('Первая задача из psql');
SELECT id, title, done, created_at FROM public.tasks ORDER BY id;
