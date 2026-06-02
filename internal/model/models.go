package model

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	Password  string    `json:"-"` // Пароль не возвращается в JSON
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Post struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	AuthorID  int       `json:"author_id"`
	Author    *User     `json:"author,omitempty"` // Автор (опционально)
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Comment struct {
	ID        int       `json:"id"`
	PostID    int       `json:"post_id"`
	UserID    int       `json:"user_id"`
	Content   string    `json:"content"`
	Author    *User     `json:"author,omitempty"` // Автор комментария
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Структуры для запросов

// RegisterRequest запрос на регистрацию
type RegisterRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginRequest запрос на вход
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse ответ на успешный вход
type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// CreatePostRequest запрос на создание поста
type CreatePostRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// UpdatePostRequest запрос на обновление поста
type UpdatePostRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// CreateCommentRequest запрос на создание комментария
type CreateCommentRequest struct {
	Content string `json:"content"`
}

// Пагинация

// PaginationParams параметры пагинации
type PaginationParams struct {
	Limit  int
	Offset int
}

// PostsResponse ответ со списком постов и пагинацией
type PostsResponse struct {
	Posts      []Post `json:"posts"`
	TotalCount int    `json:"total_count"`
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
}

// Методы валидации

// Validate проверяет корректность данных регистрации
func (r *RegisterRequest) Validate() error {
	if r.Email == "" {
		return errors.New("email обязателен")
	}
	if !isValidEmail(r.Email) {
		return errors.New("некорректный формат email")
	}
	if r.Username == "" {
		return errors.New("username обязателен")
	}
	if len(r.Username) < 3 {
		return errors.New("username должен быть не менее 3 символов")
	}
	if len(r.Password) < 6 {
		return errors.New("пароль должен быть не менее 6 символов")
	}
	return nil
}

// Validate проверяет корректность данных входа
func (r *LoginRequest) Validate() error {
	if r.Email == "" {
		return errors.New("email обязателен")
	}
	if r.Password == "" {
		return errors.New("пароль обязателен")
	}
	return nil
}

// Validate проверяет корректность данных поста
func (r *CreatePostRequest) Validate() error {
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("заголовок не может быть пустым")
	}
	if len(r.Title) > 200 {
		return errors.New("заголовок не должен превышать 200 символов")
	}
	if strings.TrimSpace(r.Content) == "" {
		return errors.New("содержимое не может быть пустым")
	}
	return nil
}

// Validate проверяет корректность данных комментария
func (r *CreateCommentRequest) Validate() error {
	if strings.TrimSpace(r.Content) == "" {
		return errors.New("комментарий не может быть пустым")
	}
	if len(r.Content) > 1000 {
		return errors.New("комментарий не должен превышать 1000 символов")
	}
	return nil
}

// isValidEmail проверяет корректность email
func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}
