# Blog API

REST API для блог-платформы на Go с JWT аутентификацией.


## Содержание

- [Функционал](#функционал)
- [Запуск](#запуск)
- [Примеры запросов](#примеры-запросов)
- [Технологии](#технологии)
- [Безопасность](#безопасность)

## Функционал

### Пользователи
- Регистрация `POST /api/register`
- Вход `POST /api/login`

### Посты
- Создание поста `POST /api/posts` (только авторизованные)
- Список постов `GET /api/posts` (пагинация: limit/offset)
- Получение поста `GET /api/posts/{id}`
- Обновление поста `PUT /api/posts/{id}` (только автор)
- Удаление поста `DELETE /api/posts/{id}` (только автор)

### Комментарии
- Создание комментария `POST /api/posts/{postId}/comments`
- Список комментариев `GET /api/posts/{postId}/comments`

### Health check
- `GET /api/health`

## Запуск

```bash
# Клонирование репозитория
git clone https://github.com/winlu2303/blog-api.git
cd blog-api

# Инициализация модуля
go mod init blog-api
go mod tidy

# Запустить PostgreSQL
docker-compose up -d

# Запуск сервера
go run .

go run cmd/api/main.go
```

## Примеры запросов

```bash

# Проверка Health

curl -X GET http://localhost:8080/api/health

# Регистрация

curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","username":"user","password":"123456"}'

# Вход (логин с получением токена)

curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"123456"}'

# Создание поста (с токеном)

  curl -X POST http://localhost:8080/api/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"title":"Мой пост","content":"Содержание поста"}'

# Получение списка постов

curl -X GET http://localhost:8080/api/posts

# Получение поста по ID

curl -X GET http://localhost:8080/api/posts/1

# Добавление комментария

curl -X POST http://localhost:8080/api/posts/1/comments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"content":"Отличный пост!"}'

curl -X GET http://localhost:8080/api/posts/1/comments

# Обновление поста (только автор)

curl -X PUT http://localhost:8080/api/posts/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title":"Обновлённый заголовок","content":"Обновлённое содержание"}'

# Удаление поста (только автор)

curl -X DELETE http://localhost:8080/api/posts/1 \
  -H "Authorization: Bearer $TOKEN"

# Пагинация
# Первая страница (первые 5 постов)

curl "http://localhost:8080/api/posts?limit=5&offset=0"

# Вторая страница (следующие 5 постов)
curl "http://localhost:8080/api/posts?limit=5&offset=5"
```

## Технологии

- Go 1.21
- PostgreSQL
- JWT (golang-jwt/jwt)
- bcrypt
- gorilla/mux

## Безопасность

- Пароли хешируются bcrypt
- JWT токены с 24-часовым сроком действия
- Проверка прав доступа (только автор управляет постом)
- Защита от SQL-инъекций (параметризованные запросы)