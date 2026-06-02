-- Тестовые данные для разработки
INSERT INTO users (email, username, password_hash) 
VALUES 
    ('admin@example.com', 'admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy'),
    ('user@example.com', 'user', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy')
ON CONFLICT (email) DO NOTHING;

INSERT INTO posts (title, content, author_id) 
VALUES 
    ('Первый пост', 'Содержание первого поста', 1),
    ('Второй пост', 'Содержание второго поста', 2)
ON CONFLICT DO NOTHING;