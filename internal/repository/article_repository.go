package repository

import (
	"context"
	"database/sql"
	"fmt"

	"go-server-template/internal/domain"
)

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) List(ctx context.Context) ([]domain.Article, error) {
	rows, err := r.db.QueryContext(ctx, `
select id, title, body, created_at
from articles
order by id desc`)
	if err != nil {
		return nil, fmt.Errorf("list articles: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Article, 0)
	for rows.Next() {
		var item domain.Article
		if err := rows.Scan(&item.ID, &item.Title, &item.Body, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan article: %w", err)
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *ArticleRepository) Create(ctx context.Context, title, body string) (*domain.Article, error) {
	var item domain.Article
	err := r.db.QueryRowContext(ctx, `
insert into articles (title, body)
values ($1, $2)
returning id, title, body, created_at`,
		title, body,
	).Scan(&item.ID, &item.Title, &item.Body, &item.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create article: %w", err)
	}

	return &item, nil
}
