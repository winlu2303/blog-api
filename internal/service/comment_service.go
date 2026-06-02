package service

import (
	"context"
	"errors"
	"strings"

	"blog-api/internal/model"
	"blog-api/internal/repository"
)

// Ошибки сервиса комментариев
var (
	ErrCommentNotFound = errors.New("комментарий не найден")
	ErrEmptyComment    = errors.New("комментарий не может быть пустым")
	ErrCommentTooLong  = errors.New("комментарий не должен превышать 1000 символов")
)

// CommentService управляет бизнес-логикой комментариев
type CommentService struct {
	commentRepo *repository.CommentRepository
	postRepo    *repository.PostRepository
	userRepo    *repository.UserRepository
}

// NewCommentService создаёт новый экземпляр CommentService
func NewCommentService(
	commentRepo *repository.CommentRepository,
	postRepo *repository.PostRepository,
	userRepo *repository.UserRepository,
) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
		postRepo:    postRepo,
		userRepo:    userRepo,
	}
}

// CreateComment создаёт новый комментарий
func (s *CommentService) CreateComment(ctx context.Context, postID, userID int, req *model.CreateCommentRequest) (*model.Comment, error) {
	// Валидация входных данных
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Проверяем, существует ли пост
	_, err := s.postRepo.GetByID(postID)
	if err != nil {
		if err == repository.ErrPostNotFound {
			return nil, ErrPostNotFound
		}
		return nil, err
	}

	// Проверяем, существует ли автор
	author, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	// Создаём комментарий
	comment := &model.Comment{
		PostID:  postID,
		UserID:  userID,
		Content: strings.TrimSpace(req.Content),
		Author:  author,
	}

	if err := s.commentRepo.Create(comment); err != nil {
		return nil, err
	}

	return comment, nil
}

// GetCommentsByPostID возвращает все комментарии к посту
func (s *CommentService) GetCommentsByPostID(ctx context.Context, postID int) ([]model.Comment, error) {
	// Проверяем, существует ли пост
	_, err := s.postRepo.GetByID(postID)
	if err != nil {
		if err == repository.ErrPostNotFound {
			return nil, ErrPostNotFound
		}
		return nil, err
	}

	comments, err := s.commentRepo.GetByPostID(postID)
	if err != nil {
		return nil, err
	}

	return comments, nil
}
