package handler

import (
	"net/http"

	"blog-api/pkg/response"
)

// HealthHandler обрабатывает проверку состояния сервиса
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	response.Success(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}
