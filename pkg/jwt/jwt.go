package jwt

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Контекстные ключи для хранения данных пользователя
type contextKey string

const (
	UserIDKey    contextKey = "user_id"
	UserEmailKey contextKey = "user_email"
	UsernameKey  contextKey = "username"
)

// Claims содержит данные пользователя в токене
type Claims struct {
	UserID   int    `json:"user_id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// Generator отвечает за генерацию и валидацию JWT токенов
type Generator struct {
	secret     []byte
	expiryTime time.Duration
}

// NewGenerator создаёт новый генератор JWT
func NewGenerator(secret []byte, expiryTime time.Duration) *Generator {
	return &Generator{
		secret:     secret,
		expiryTime: expiryTime,
	}
}

// Generate создаёт новый JWT токен для пользователя
func (g *Generator) Generate(userID int, email, username string) (string, error) {
	claims := Claims{
		UserID:   userID,
		Email:    email,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(g.expiryTime)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(g.secret)
	if err != nil {
		return "", errors.New("не удалось сгенерировать токен")
	}

	return tokenString, nil
}

// Validate проверяет JWT токен и возвращает claims
func (g *Generator) Validate(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("неподдерживаемый метод подписи")
		}
		return g.secret, nil
	})

	if err != nil {
		return nil, errors.New("невалидный токен")
	}

	if !token.Valid {
		return nil, errors.New("токен недействителен")
	}

	return claims, nil
}

// AuthMiddleware создаёт middleware для проверки JWT токена
func (g *Generator) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Получаем заголовок Authorization
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			sendError(w, http.StatusUnauthorized, "отсутствует заголовок Authorization")
			return
		}

		// Проверяем формат Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			sendError(w, http.StatusUnauthorized, "неверный формат токена. Используйте: Bearer <token>")
			return
		}

		tokenString := parts[1]

		// Валидируем токен
		claims, err := g.Validate(tokenString)
		if err != nil {
			sendError(w, http.StatusUnauthorized, err.Error())
			return
		}

		// Добавляем данные пользователя в контекст
		ctx := r.Context()
		ctx = context.WithValue(ctx, UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, UserEmailKey, claims.Email)
		ctx = context.WithValue(ctx, UsernameKey, claims.Username)

		next(w, r.WithContext(ctx))
	}
}

// GetUserIDFromContext извлекает ID пользователя из контекста
func GetUserIDFromContext(ctx context.Context) (int, bool) {
	userID, ok := ctx.Value(UserIDKey).(int)
	return userID, ok
}

// sendError отправляет ошибку в формате JSON
func sendError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write([]byte(`{"error":"` + message + `"}`))
}
