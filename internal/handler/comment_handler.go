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

// CommentHandler обрабатывает запросы комментариев
type CommentHandler struct {
	commentService *service.CommentService
}

// NewCommentHandler создаёт новый экземпляр CommentHandler
func NewCommentHandler(commentService *service.CommentService) *CommentHandler {
	return &CommentHandler{
		commentService: commentService,
	}
}

// CreateComment обрабатывает POST /api/posts/{postId}/comments
func (h *CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	// Получаем ID пользователя из контекста
	userID, ok := jwt.GetUserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	// Получаем ID поста из URL
	vars := mux.Vars(r)
	postIdStr := vars["postId"]
	postID, err := strconv.Atoi(postIdStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Неверный ID поста")
		return
	}

	// Декодируем JSON
	var req model.CreateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Неверный формат запроса")
		return
	}

	// Вызываем сервис
	comment, err := h.commentService.CreateComment(r.Context(), postID, userID, &req)
	if err != nil {
		switch err {
		case service.ErrPostNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	response.Success(w, http.StatusCreated, comment)
}

// GetCommentsByPost обрабатывает GET /api/posts/{postId}/comments
func (h *CommentHandler) GetCommentsByPost(w http.ResponseWriter, r *http.Request) {
	// Получаем ID поста из URL
	vars := mux.Vars(r)
	postIdStr := vars["postId"]
	postID, err := strconv.Atoi(postIdStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Неверный ID поста")
		return
	}

	// Вызываем сервис
	comments, err := h.commentService.GetCommentsByPostID(r.Context(), postID)
	if err != nil {
		if err == service.ErrPostNotFound {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	response.Success(w, http.StatusOK, comments)
}
