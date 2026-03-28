package services

import (
	"database/sql"
	"errors"

	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/models"
)

// ArticleRepository persists articles.
type ArticleRepository interface {
	Create(userID int64, title, content string) (int64, error)
	All(userID int64) ([]models.Result, error)
	One(userID, id int64) (models.Article, error)
	Update(userID, id int64, title, content string) error
	Delete(userID, id int64) error
}

// ArticleService handles article-related business logic.
type ArticleService interface {
	Create(userID int64, form forms.CreateArticleForm) (int64, error)
	All(userID int64) ([]models.Result, error)
	One(userID, id int64) (models.Article, error)
	Update(userID, id int64, form forms.CreateArticleForm) error
	Delete(userID, id int64) error
}

type articleService struct {
	articles ArticleRepository
}

// NewArticleService creates an article service implementation.
func NewArticleService(articles ArticleRepository) ArticleService {
	return &articleService{articles: articles}
}

func (s *articleService) Create(userID int64, form forms.CreateArticleForm) (int64, error) {
	id, err := s.articles.Create(userID, form.Title, form.Content)
	if err != nil {
		return 0, ErrUnexpectedServiceState
	}

	return id, nil
}

func (s *articleService) All(userID int64) ([]models.Result, error) {
	results, err := s.articles.All(userID)
	if err != nil {
		return nil, ErrUnexpectedServiceState
	}

	return results, nil
}

func (s *articleService) One(userID, id int64) (models.Article, error) {
	article, err := s.articles.One(userID, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Article{}, ErrResourceNotFound
		}
		return models.Article{}, ErrUnexpectedServiceState
	}

	return article, nil
}

func (s *articleService) Update(userID, id int64, form forms.CreateArticleForm) error {
	if err := s.articles.Update(userID, id, form.Title, form.Content); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrResourceNotFound
		}
		return ErrUnexpectedServiceState
	}

	return nil
}

func (s *articleService) Delete(userID, id int64) error {
	if err := s.articles.Delete(userID, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrResourceNotFound
		}
		return ErrUnexpectedServiceState
	}

	return nil
}
