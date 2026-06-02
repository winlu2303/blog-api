package response

import (
	"encoding/json"
	"net/http"
)

// Response представляет стандартный ответ API
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// JSON отправляет JSON ответ с указанным статусом
func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// Success отправляет успешный ответ
func Success(w http.ResponseWriter, status int, data interface{}) {
	JSON(w, status, Response{
		Success: true,
		Data:    data,
	})
}

// Error отправляет ответ с ошибкой
func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, Response{
		Success: false,
		Error:   message,
	})
}
