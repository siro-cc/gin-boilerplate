package services

import (
	"strings"

	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/models"
)

// PasswordHasher hashes and verifies passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hashedPassword, password string) error
}

// UserRepository persists users.
type UserRepository interface {
	FindByEmail(email string) (models.User, error)
	ExistsByEmail(email string) (bool, error)
	Create(name, email, hashedPassword string) (models.User, error)
	One(userID int64) (models.User, error)
}

// UserService handles user-related business logic.
type UserService interface {
	Login(form forms.LoginForm) (models.User, models.Token, error)
	Register(form forms.RegisterForm) (models.User, error)
	One(userID int64) (models.User, error)
}

type userService struct {
	users  UserRepository
	issuer TokenIssuer
	hasher PasswordHasher
}

// NewUserService creates a user service implementation.
func NewUserService(users UserRepository, issuer TokenIssuer, hasher PasswordHasher) UserService {
	return &userService{
		users:  users,
		issuer: issuer,
		hasher: hasher,
	}
}

func (s *userService) Login(form forms.LoginForm) (models.User, models.Token, error) {
	user, err := s.users.FindByEmail(normalizeEmail(form.Email))
	if err != nil {
		return models.User{}, models.Token{}, ErrInvalidLoginDetails
	}

	if err := s.hasher.Compare(user.Password, form.Password); err != nil {
		return models.User{}, models.Token{}, ErrInvalidLoginDetails
	}

	token, err := s.issuer.Issue(user.ID)
	if err != nil {
		return models.User{}, models.Token{}, err
	}

	return user, token, nil
}

func (s *userService) Register(form forms.RegisterForm) (models.User, error) {
	normalizedEmail := normalizeEmail(form.Email)

	exists, err := s.users.ExistsByEmail(normalizedEmail)
	if err != nil {
		return models.User{}, ErrUnexpectedServiceState
	}

	if exists {
		return models.User{}, ErrEmailAlreadyExists
	}

	hashedPassword, err := s.hasher.Hash(form.Password)
	if err != nil {
		return models.User{}, ErrUnexpectedServiceState
	}

	user, err := s.users.Create(form.Name, normalizedEmail, hashedPassword)
	if err != nil {
		return models.User{}, ErrUnexpectedServiceState
	}

	return user, nil
}

func (s *userService) One(userID int64) (models.User, error) {
	return s.users.One(userID)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
