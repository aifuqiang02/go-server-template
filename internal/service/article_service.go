package service

import (
	"context"
	"errors"
	"strings"

	"go-server-template/internal/domain"
	"go-server-template/internal/repository"
)

var ErrInvalidArgument = errors.New("invalid argument")

type ArticleService struct {
	repo *repository.ArticleRepository
}

func NewArticleService(repo *repository.ArticleRepository) *ArticleService {
	return &ArticleService{repo: repo}
}

func (s *ArticleService) List(ctx context.Context) ([]domain.Article, error) {
	return s.repo.List(ctx)
}

func (s *ArticleService) Create(ctx context.Context, title, body string) (*domain.Article, error) {
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)

	if title == "" {
		return nil, ErrInvalidArgument
	}

	return s.repo.Create(ctx, title, body)
}
