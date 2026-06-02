package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"blog-api/internal/model"
	"blog-api/internal/service"
	"blog-api/pkg/jwt"
	"blog-api/pkg/response"
)

// PostHandler обрабатывает запросы постов
type PostHandler struct {
	postService *service.PostService
}

// NewPostHandler создаёт новый экземпляр PostHandler
func NewPostHandler(postService *service.PostService) *PostHandler {
	return &PostHandler{
		postService: postService,
	}
}

// CreatePost обрабатывает POST /api/posts
func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	// Получаем ID пользователя из контекста (установлен JWT middleware)
	userID, ok := jwt.GetUserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	// Декодируем JSON
	var req model.CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Неверный формат запроса")
		return
	}

	// Вызываем сервис
	post, err := h.postService.CreatePost(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, post)
}

// GetPost обрабатывает GET /api/posts/{id}
func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	// Получаем ID из URL
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Неверный ID поста")
		return
	}

	// Вызываем сервис
	post, err := h.postService.GetPostByID(r.Context(), id)
	if err != nil {
		if err == service.ErrPostNotFound {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	response.Success(w, http.StatusOK, post)
}

// GetAllPosts обрабатывает GET /api/posts
func (h *PostHandler) GetAllPosts(w http.ResponseWriter, r *http.Request) {
	// Получаем параметры пагинации из query string
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 20
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	offset := 0
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	// Вызываем сервис
	resp, err := h.postService.GetAllPosts(r.Context(), limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	response.Success(w, http.StatusOK, resp)
}

// UpdatePost обрабатывает PUT /api/posts/{id}
func (h *PostHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	// Получаем ID пользователя из контекста
	userID, ok := jwt.GetUserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	// Получаем ID поста из URL
	vars := mux.Vars(r)
	idStr := vars["id"]
	postID, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Неверный ID поста")
		return
	}

	// Декодируем JSON
	var req model.UpdatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Неверный формат запроса")
		return
	}

	// Вызываем сервис
	post, err := h.postService.UpdatePost(r.Context(), postID, userID, &req)
	if err != nil {
		switch err {
		case service.ErrPostNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		case service.ErrForbidden:
			response.Error(w, http.StatusForbidden, err.Error())
		default:
			response.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	response.Success(w, http.StatusOK, post)
}

// DeletePost обрабатывает DELETE /api/posts/{id}
func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	// Получаем ID пользователя из контекста
	userID, ok := jwt.GetUserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	// Получаем ID поста из URL
	vars := mux.Vars(r)
	idStr := vars["id"]
	postID, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Неверный ID поста")
		return
	}

	// Вызываем сервис
	err = h.postService.DeletePost(r.Context(), postID, userID)
	if err != nil {
		switch err {
		case service.ErrPostNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		case service.ErrForbidden:
			response.Error(w, http.StatusForbidden, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		}
		return
	}

	response.Success(w, http.StatusNoContent, nil)
}
