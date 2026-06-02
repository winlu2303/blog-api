package handler

import (
	"encoding/json"
	"net/http"

	"blog-api/internal/model"
	"blog-api/internal/service"
	"blog-api/pkg/response"
)

// AuthHandler обрабатывает запросы аутентификации
type AuthHandler struct {
	userService *service.UserService
}

// NewAuthHandler создаёт новый экземпляр AuthHandler
func NewAuthHandler(userService *service.UserService) *AuthHandler {
	return &AuthHandler{
		userService: userService,
	}
}

// Register обрабатывает POST /api/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	// Декодируем JSON
	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Неверный формат запроса")
		return
	}

	// Вызываем сервис
	user, token, err := h.userService.Register(r.Context(), &req)
	if err != nil {
		switch err {
		case service.ErrEmailExists:
			response.Error(w, http.StatusConflict, err.Error())
		case service.ErrUsernameExists:
			response.Error(w, http.StatusConflict, err.Error())
		default:
			response.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	// Отправляем ответ
	resp := model.LoginResponse{
		Token: token,
		User:  *user,
	}
	response.Success(w, http.StatusCreated, resp)
}

// Login обрабатывает POST /api/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	// Декодируем JSON
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Неверный формат запроса")
		return
	}

	// Вызываем сервис
	user, token, err := h.userService.Login(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}

	// Отправляем ответ
	resp := model.LoginResponse{
		Token: token,
		User:  *user,
	}
	response.Success(w, http.StatusOK, resp)
}
