select u.id, u.name, u.email from users u where u.active = true order by u.created_at desc limit 10
