package service

import (
	"context"
	"errors"
	"strings"

	"blog-api/internal/model"
	"blog-api/internal/repository"
)

// Ошибки сервиса постов
var (
	ErrPostNotFound = errors.New("пост не найден")
	ErrForbidden    = errors.New("доступ запрещён: вы не автор этого поста")
	ErrEmptyTitle   = errors.New("заголовок не может быть пустым")
	ErrTitleTooLong = errors.New("заголовок не должен превышать 200 символов")
	ErrEmptyContent = errors.New("содержимое не может быть пустым")
)

// PostService управляет бизнес-логикой постов
type PostService struct {
	postRepo *repository.PostRepository
	userRepo *repository.UserRepository
}

// NewPostService создаёт новый экземпляр PostService
func NewPostService(postRepo *repository.PostRepository, userRepo *repository.UserRepository) *PostService {
	return &PostService{
		postRepo: postRepo,
		userRepo: userRepo,
	}
}

// CreatePost создаёт новый пост
func (s *PostService) CreatePost(ctx context.Context, authorID int, req *model.CreatePostRequest) (*model.Post, error) {
	// Валидация входных данных
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Проверяем, существует ли автор
	author, err := s.userRepo.GetByID(authorID)
	if err != nil {
		return nil, err
	}

	// Создаём пост
	post := &model.Post{
		Title:    strings.TrimSpace(req.Title),
		Content:  strings.TrimSpace(req.Content),
		AuthorID: authorID,
		Author:   author,
	}

	if err := s.postRepo.Create(post); err != nil {
		return nil, err
	}

	return post, nil
}

// GetPostByID возвращает пост по ID
func (s *PostService) GetPostByID(ctx context.Context, id int) (*model.Post, error) {
	post, err := s.postRepo.GetByID(id)
	if err != nil {
		if err == repository.ErrPostNotFound {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	return post, nil
}

// GetAllPosts возвращает список постов с пагинацией
func (s *PostService) GetAllPosts(ctx context.Context, limit, offset int) (*model.PostsResponse, error) {
	// Валидация параметров пагинации
	if limit <= 0 || limit > 100 {
		limit = 20 // значение по умолчанию
	}
	if offset < 0 {
		offset = 0
	}

	posts, totalCount, err := s.postRepo.GetAll(limit, offset)
	if err != nil {
		return nil, err
	}

	return &model.PostsResponse{
		Posts:      posts,
		TotalCount: totalCount,
		Limit:      limit,
		Offset:     offset,
	}, nil
}

// UpdatePost обновляет пост (только для автора)
func (s *PostService) UpdatePost(ctx context.Context, postID, userID int, req *model.UpdatePostRequest) (*model.Post, error) {
	// Проверяем, существует ли пост
	post, err := s.postRepo.GetByID(postID)
	if err != nil {
		if err == repository.ErrPostNotFound {
			return nil, ErrPostNotFound
		}
		return nil, err
	}

	// Проверяем права доступа (только автор)
	if post.AuthorID != userID {
		return nil, ErrForbidden
	}

	// Валидация входных данных
	if strings.TrimSpace(req.Title) == "" {
		return nil, ErrEmptyTitle
	}
	if len(req.Title) > 200 {
		return nil, ErrTitleTooLong
	}
	if strings.TrimSpace(req.Content) == "" {
		return nil, ErrEmptyContent
	}

	// Обновляем пост
	post.Title = strings.TrimSpace(req.Title)
	post.Content = strings.TrimSpace(req.Content)

	if err := s.postRepo.Update(post); err != nil {
		return nil, err
	}

	return post, nil
}

// DeletePost удаляет пост (только для автора)
func (s *PostService) DeletePost(ctx context.Context, postID, userID int) error {
	// Проверяем, существует ли пост
	post, err := s.postRepo.GetByID(postID)
	if err != nil {
		if err == repository.ErrPostNotFound {
			return ErrPostNotFound
		}
		return err
	}

	// Проверяем права доступа (только автор)
	if post.AuthorID != userID {
		return ErrForbidden
	}

	// Удаляем пост
	return s.postRepo.Delete(postID)
}
