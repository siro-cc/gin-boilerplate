package models

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

type UserLoginResponse struct {
	User    User   `json:"user"`
	Token   Token  `json:"token"`
	Message string `json:"message"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

// User ...
type User struct {
	ID        int64  `db:"id" json:"id"`
	Email     string `db:"email" json:"email"`
	Password  string `db:"password" json:"-"`
	Name      string `db:"name" json:"name"`
	UpdatedAt int64  `db:"updated_at" json:"-"`
	CreatedAt int64  `db:"created_at" json:"-"`
}

// UserRepository persists users in the configured SQL database.
type UserRepository struct {
	db *sqlx.DB
}

const userProjection = `
	id,
	email,
	password,
	name,
	updated_at,
	created_at
`

type userRow struct {
	ID        int64     `db:"id"`
	Email     string    `db:"email"`
	Password  string    `db:"password"`
	Name      string    `db:"name"`
	UpdatedAt time.Time `db:"updated_at"`
	CreatedAt time.Time `db:"created_at"`
}

func (r userRow) toUser() User {
	return User{
		ID:        r.ID,
		Email:     r.Email,
		Password:  r.Password,
		Name:      r.Name,
		UpdatedAt: unixTimestamp(r.UpdatedAt),
		CreatedAt: unixTimestamp(r.CreatedAt),
	}
}

func normalizeStoredEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// NewUserRepository creates a user repository.
func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

// FindByEmail returns a single user by email.
func (r *UserRepository) FindByEmail(email string) (User, error) {
	if r.db == nil {
		return User{}, errors.New("database is not initialized")
	}

	email = normalizeStoredEmail(email)

	var row userRow
	err := r.db.Get(&row, r.db.Rebind("SELECT "+userProjection+" FROM users WHERE email=? LIMIT 1"), email)
	if err != nil {
		return User{}, err
	}

	return row.toUser(), nil
}

// ExistsByEmail checks whether a user already exists.
func (r *UserRepository) ExistsByEmail(email string) (bool, error) {
	if r.db == nil {
		return false, errors.New("database is not initialized")
	}

	email = normalizeStoredEmail(email)

	var exists bool
	if err := r.db.Get(&exists, r.db.Rebind("SELECT EXISTS(SELECT 1 FROM users WHERE email=?)"), email); err != nil {
		return false, err
	}

	return exists, nil
}

// Create inserts a new user.
func (r *UserRepository) Create(name, email, hashedPassword string) (User, error) {
	if r.db == nil {
		return User{}, errors.New("database is not initialized")
	}

	email = normalizeStoredEmail(email)

	id, err := insertAndReturnID(
		r.db,
		`INSERT INTO users(email, password, name)
		 VALUES(?, ?, ?)`,
		email,
		hashedPassword,
		name,
	)
	if err != nil {
		return User{}, err
	}

	return r.One(id)
}

// One returns a user by id.
func (r *UserRepository) One(userID int64) (User, error) {
	if r.db == nil {
		return User{}, errors.New("database is not initialized")
	}

	var row userRow
	err := r.db.Get(&row, r.db.Rebind("SELECT "+userProjection+" FROM users WHERE id=? LIMIT 1"), userID)
	if err != nil {
		return User{}, err
	}

	return row.toUser(), nil
}

// UpdateName updates a user's display name and returns the updated profile.
func (r *UserRepository) UpdateName(userID int64, name string) (User, error) {
	if r.db == nil {
		return User{}, errors.New("database is not initialized")
	}

	operation, err := r.db.Exec(
		r.db.Rebind(`UPDATE users
		 SET name=?
		 WHERE id=?`),
		name,
		userID,
	)
	if err != nil {
		return User{}, err
	}

	affected, err := rowsAffected(operation)
	if err != nil {
		return User{}, err
	}
	if affected == 0 {
		return User{}, sql.ErrNoRows
	}

	return r.One(userID)
}
