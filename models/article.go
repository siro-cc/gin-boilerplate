package models

import (
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
)

// AllArticleResponse is the API response shape for article collections.
type AllArticleResponse struct {
	Results []Result `json:"results"`
}

// OneArticleResponse is the API response shape for a single article.
type OneArticleResponse struct {
	Data Article `json:"data"`
}

// Result groups article data with list metadata.
type Result struct {
	Data []Article `json:"data"`
	Meta Meta      `json:"meta"`
}

// ArticleResponse documents article payloads in Swagger.
type ArticleResponse struct {
	ID        int64        `json:"id"`
	Title     string       `json:"title"`
	Content   string       `json:"content"`
	UpdatedAt int64        `json:"updated_at"`
	CreatedAt int64        `json:"created_at"`
	User      UserResponse `json:"user"`
}

// UserResponse documents an article author payload.
type UserResponse struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Meta contains article list metadata.
type Meta struct {
	Total int `json:"total"`
}

// Article is the repository and API model for an article.
type Article struct {
	ID        int64        `db:"id" json:"id"`
	UserID    int64        `db:"user_id" json:"-"`
	Title     string       `db:"title" json:"title"`
	Content   string       `db:"content" json:"content"`
	UpdatedAt int64        `db:"updated_at" json:"updated_at"`
	CreatedAt int64        `db:"created_at" json:"created_at"`
	User      UserResponse `json:"user"`
}

type articleRow struct {
	ID          int64     `db:"id"`
	UserID      int64     `db:"user_id"`
	Title       string    `db:"title"`
	Content     string    `db:"content"`
	UpdatedAt   time.Time `db:"updated_at"`
	CreatedAt   time.Time `db:"created_at"`
	AuthorID    int64     `db:"author_id"`
	AuthorName  string    `db:"author_name"`
	AuthorEmail string    `db:"author_email"`
}

func (r articleRow) toArticle() Article {
	return Article{
		ID:        r.ID,
		UserID:    r.UserID,
		Title:     r.Title,
		Content:   r.Content,
		UpdatedAt: unixTimestamp(r.UpdatedAt),
		CreatedAt: unixTimestamp(r.CreatedAt),
		User: UserResponse{
			ID:    r.AuthorID,
			Name:  r.AuthorName,
			Email: r.AuthorEmail,
		},
	}
}

// ArticleRepository persists articles in the configured SQL database.
type ArticleRepository struct {
	db *sqlx.DB
}

// NewArticleRepository creates an article repository.
func NewArticleRepository(db *sqlx.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

// Create inserts a new article.
func (r *ArticleRepository) Create(userID int64, title, content string) (int64, error) {
	if r.db == nil {
		return 0, errors.New("database is not initialized")
	}

	return insertAndReturnID(
		r.db,
		"INSERT INTO article(user_id, title, content) VALUES(?, ?, ?)",
		userID,
		title,
		content,
	)
}

// One returns an article by id.
func (r *ArticleRepository) One(userID, id int64) (Article, error) {
	if r.db == nil {
		return Article{}, errors.New("database is not initialized")
	}

	var row articleRow
	err := r.db.Get(
		&row,
		r.db.Rebind(`SELECT
			a.id,
			a.user_id,
			a.title,
			a.content,
			a.updated_at,
			a.created_at,
			u.id AS author_id,
			u.name AS author_name,
			u.email AS author_email
		FROM article a
		JOIN users u ON a.user_id = u.id
		WHERE a.user_id=? AND a.id=?
		LIMIT 1`),
		userID,
		id,
	)
	if err != nil {
		return Article{}, err
	}

	return row.toArticle(), nil
}

// All returns all articles for a user.
func (r *ArticleRepository) All(userID int64) ([]Result, error) {
	if r.db == nil {
		return nil, errors.New("database is not initialized")
	}

	var rows []articleRow
	err := r.db.Select(
		&rows,
		r.db.Rebind(`SELECT
			a.id,
			a.user_id,
			a.title,
			a.content,
			a.updated_at,
			a.created_at,
			u.id AS author_id,
			u.name AS author_name,
			u.email AS author_email
		FROM article a
		JOIN users u ON a.user_id = u.id
		WHERE a.user_id=?
		ORDER BY a.id DESC`),
		userID,
	)
	if err != nil {
		return nil, err
	}

	articles := make([]Article, 0, len(rows))
	for _, row := range rows {
		articles = append(articles, row.toArticle())
	}

	return []Result{
		{
			Data: articles,
			Meta: Meta{Total: len(articles)},
		},
	}, nil
}

// Update updates an article.
func (r *ArticleRepository) Update(userID, id int64, title, content string) error {
	if r.db == nil {
		return errors.New("database is not initialized")
	}

	operation, err := r.db.Exec(
		r.db.Rebind("UPDATE article SET title=?, content=? WHERE id=? AND user_id=?"),
		title,
		content,
		id,
		userID,
	)
	if err != nil {
		return err
	}

	success, _ := rowsAffected(operation)
	if success == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// Delete deletes an article.
func (r *ArticleRepository) Delete(userID, id int64) error {
	if r.db == nil {
		return errors.New("database is not initialized")
	}

	operation, err := r.db.Exec(r.db.Rebind("DELETE FROM article WHERE id=? AND user_id=?"), id, userID)
	if err != nil {
		return err
	}

	success, _ := rowsAffected(operation)
	if success == 0 {
		return sql.ErrNoRows
	}

	return nil
}
