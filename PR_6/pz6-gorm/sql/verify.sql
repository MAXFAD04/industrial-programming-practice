SELECT current_database(), current_user;
SELECT id, name, email FROM users ORDER BY id;
SELECT id, title, user_id FROM notes ORDER BY id;
SELECT id, name FROM tags ORDER BY id;
SELECT note_id, tag_id FROM note_tags ORDER BY note_id, tag_id;
SELECT n.id, n.title, u.email, t.name AS tag
FROM notes n JOIN users u ON u.id=n.user_id
LEFT JOIN note_tags nt ON nt.note_id=n.id
LEFT JOIN tags t ON t.id=nt.tag_id
ORDER BY n.id,t.id;
