package repository

import (
	"database/sql"
	"errors"
	"time"

	"blog-api/internal/model"
)

// Ошибки репозитория постов
var (
	ErrPostNotFound = errors.New("пост не найден")
)

// PostRepository управляет операциями с постами в БД
type PostRepository struct {
	db *sql.DB
}

// NewPostRepository создаёт новый экземпляр PostRepository
func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{db: db}
}

// Create сохраняет новый пост в базе данных
func (r *PostRepository) Create(post *model.Post) error {
	query := `
		INSERT INTO posts (title, content, author_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	now := time.Now()
	err := r.db.QueryRow(
		query,
		post.Title,
		post.Content,
		post.AuthorID,
		now,
		now,
	).Scan(&post.ID, &post.CreatedAt, &post.UpdatedAt)

	return err
}

// GetByID находит пост по ID с информацией об авторе
func (r *PostRepository) GetByID(id int) (*model.Post, error) {
	query := `
		SELECT p.id, p.title, p.content, p.author_id, p.created_at, p.updated_at,
		       u.id, u.email, u.username, u.created_at, u.updated_at
		FROM posts p
		JOIN users u ON p.author_id = u.id
		WHERE p.id = $1
	`

	var post model.Post
	var author model.User

	err := r.db.QueryRow(query, id).Scan(
		&post.ID,
		&post.Title,
		&post.Content,
		&post.AuthorID,
		&post.CreatedAt,
		&post.UpdatedAt,
		&author.ID,
		&author.Email,
		&author.Username,
		&author.CreatedAt,
		&author.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}

	post.Author = &author
	return &post, nil
}

// GetAll возвращает список постов с пагинацией и информацией об авторах
func (r *PostRepository) GetAll(limit, offset int) ([]model.Post, int, error) {
	// Сначала получаем общее количество
	countQuery := `SELECT COUNT(*) FROM posts`
	var totalCount int
	err := r.db.QueryRow(countQuery).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	// Получаем посты с пагинацией
	query := `
		SELECT p.id, p.title, p.content, p.author_id, p.created_at, p.updated_at,
		       u.id, u.email, u.username, u.created_at, u.updated_at
		FROM posts p
		JOIN users u ON p.author_id = u.id
		ORDER BY p.created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var posts []model.Post
	for rows.Next() {
		var post model.Post
		var author model.User

		err := rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.AuthorID,
			&post.CreatedAt,
			&post.UpdatedAt,
			&author.ID,
			&author.Email,
			&author.Username,
			&author.CreatedAt,
			&author.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		post.Author = &author
		posts = append(posts, post)
	}

	return posts, totalCount, nil
}

// Update обновляет существующий пост
func (r *PostRepository) Update(post *model.Post) error {
	query := `
		UPDATE posts
		SET title = $1, content = $2, updated_at = $3
		WHERE id = $4
		RETURNING updated_at
	`

	now := time.Now()
	err := r.db.QueryRow(query, post.Title, post.Content, now, post.ID).Scan(&post.UpdatedAt)
	return err
}

// Delete удаляет пост по ID
func (r *PostRepository) Delete(id int) error {
	query := `DELETE FROM posts WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrPostNotFound
	}
	return nil
}
