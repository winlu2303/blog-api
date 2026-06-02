package repository

import (
	"database/sql"
	"errors"
	"time"

	"blog-api/internal/model"
)

// Ошибки репозитория комментариев
var (
	ErrCommentNotFound = errors.New("комментарий не найден")
)

// CommentRepository управляет операциями с комментариями в БД
type CommentRepository struct {
	db *sql.DB
}

// NewCommentRepository создаёт новый экземпляр CommentRepository
func NewCommentRepository(db *sql.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

// Create сохраняет новый комментарий в базе данных
func (r *CommentRepository) Create(comment *model.Comment) error {
	query := `
		INSERT INTO comments (content, post_id, user_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	now := time.Now()
	err := r.db.QueryRow(
		query,
		comment.Content,
		comment.PostID,
		comment.UserID,
		now,
		now,
	).Scan(&comment.ID, &comment.CreatedAt, &comment.UpdatedAt)

	return err
}

// GetByPostID возвращает все комментарии к посту с информацией об авторах
func (r *CommentRepository) GetByPostID(postID int) ([]model.Comment, error) {
	query := `
		SELECT c.id, c.content, c.post_id, c.user_id, c.created_at, c.updated_at,
		       u.id, u.email, u.username, u.created_at, u.updated_at
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = $1
		ORDER BY c.created_at ASC
	`

	rows, err := r.db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []model.Comment
	for rows.Next() {
		var comment model.Comment
		var author model.User

		err := rows.Scan(
			&comment.ID,
			&comment.Content,
			&comment.PostID,
			&comment.UserID,
			&comment.CreatedAt,
			&comment.UpdatedAt,
			&author.ID,
			&author.Email,
			&author.Username,
			&author.CreatedAt,
			&author.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		comment.Author = &author
		comments = append(comments, comment)
	}

	return comments, nil
}

// Delete удаляет комментарий по ID
func (r *CommentRepository) Delete(id int) error {
	query := `DELETE FROM comments WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrCommentNotFound
	}
	return nil
}
