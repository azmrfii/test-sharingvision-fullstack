package repository

import (
	"context"
	"database/sql"
	"errors"

	"test-sharing-vision-backend/internal/model"
)

var ErrNotFound = errors.New("article not found")

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) Create(ctx context.Context, req model.ArticleRequest) (int64, error) {
	query := `INSERT INTO posts (title, content, category, status) VALUES (?, ?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query, req.Title, req.Content, req.Category, req.Status)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ArticleRepository) List(ctx context.Context, limit, offset int, status string) ([]model.Article, error) {
	var (
		rows *sql.Rows
		err  error
	)

	if status != "" {
		query := `SELECT id, title, content, category, created_date, updated_date, status
			FROM posts
			WHERE LOWER(status) = LOWER(?)
			ORDER BY id DESC
			LIMIT ? OFFSET ?`
		rows, err = r.db.QueryContext(ctx, query, status, limit, offset)
	} else {
		query := `SELECT id, title, content, category, created_date, updated_date, status
			FROM posts
			ORDER BY id DESC
			LIMIT ? OFFSET ?`
		rows, err = r.db.QueryContext(ctx, query, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	articles := make([]model.Article, 0)
	for rows.Next() {
		var a model.Article
		if err := rows.Scan(
			&a.ID,
			&a.Title,
			&a.Content,
			&a.Category,
			&a.CreatedDate,
			&a.UpdatedDate,
			&a.Status,
		); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}

	return articles, rows.Err()
}

func (r *ArticleRepository) GetByID(ctx context.Context, id int) (*model.Article, error) {
	query := `SELECT id, title, content, category, created_date, updated_date, status
		FROM posts
		WHERE id = ?`

	var a model.Article
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&a.ID,
		&a.Title,
		&a.Content,
		&a.Category,
		&a.CreatedDate,
		&a.UpdatedDate,
		&a.Status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *ArticleRepository) Update(ctx context.Context, id int, req model.ArticleRequest) error {
	query := `UPDATE posts
		SET title = ?, content = ?, category = ?, status = ?
		WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, req.Title, req.Content, req.Category, req.Status, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		exists, checkErr := r.exists(ctx, id)
		if checkErr != nil {
			return checkErr
		}
		if !exists {
			return ErrNotFound
		}
	}
	return nil
}

func (r *ArticleRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM posts WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ArticleRepository) exists(ctx context.Context, id int) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM posts WHERE id = ?`, id).Scan(&count)
	return count > 0, err
}
