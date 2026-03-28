package services

import (
	"errors"
	"testing"

	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/models"
)

type stubUserRepository struct {
	findByEmailFunc   func(email string) (models.User, error)
	existsByEmailFunc func(email string) (bool, error)
	createFunc        func(name, email, hashedPassword string) (models.User, error)
	oneFunc           func(userID int64) (models.User, error)
}

func (s stubUserRepository) FindByEmail(email string) (models.User, error) {
	return s.findByEmailFunc(email)
}

func (s stubUserRepository) ExistsByEmail(email string) (bool, error) {
	return s.existsByEmailFunc(email)
}

func (s stubUserRepository) Create(name, email, hashedPassword string) (models.User, error) {
	return s.createFunc(name, email, hashedPassword)
}

func (s stubUserRepository) One(userID int64) (models.User, error) {
	return s.oneFunc(userID)
}

type stubTokenIssuer struct {
	issueFunc func(userID int64) (models.Token, error)
}

func (s stubTokenIssuer) Issue(userID int64) (models.Token, error) {
	return s.issueFunc(userID)
}

type stubPasswordHasher struct {
	hashFunc    func(password string) (string, error)
	compareFunc func(hashedPassword, password string) error
}

func (s stubPasswordHasher) Hash(password string) (string, error) {
	return s.hashFunc(password)
}

func (s stubPasswordHasher) Compare(hashedPassword, password string) error {
	return s.compareFunc(hashedPassword, password)
}

func TestUserServiceRegisterReturnsDuplicateEmailError(t *testing.T) {
	service := NewUserService(
		stubUserRepository{
			existsByEmailFunc: func(email string) (bool, error) {
				if email != "tester@example.com" {
					t.Fatalf("expected normalized email, got %q", email)
				}
				return true, nil
			},
			createFunc: func(name, email, hashedPassword string) (models.User, error) {
				t.Fatal("create should not be called when email already exists")
				return models.User{}, nil
			},
			findByEmailFunc: func(email string) (models.User, error) { return models.User{}, nil },
			oneFunc:         func(userID int64) (models.User, error) { return models.User{}, nil },
		},
		stubTokenIssuer{issueFunc: func(userID int64) (models.Token, error) { return models.Token{}, nil }},
		stubPasswordHasher{
			hashFunc:    func(password string) (string, error) { return "", nil },
			compareFunc: func(hashedPassword, password string) error { return nil },
		},
	)

	_, err := service.Register(forms.RegisterForm{Name: "tester", Email: " Tester@Example.com ", Password: "secret"})
	if !errors.Is(err, ErrEmailAlreadyExists) {
		t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
	}
}

func TestUserServiceLoginReturnsTokenOnSuccess(t *testing.T) {
	service := NewUserService(
		stubUserRepository{
			findByEmailFunc: func(email string) (models.User, error) {
				if email != "tester@example.com" {
					t.Fatalf("expected normalized email, got %q", email)
				}
				return models.User{ID: 99, Email: email, Password: "hashed-password", Name: "tester"}, nil
			},
			existsByEmailFunc: func(email string) (bool, error) { return false, nil },
			createFunc:        func(name, email, hashedPassword string) (models.User, error) { return models.User{}, nil },
			oneFunc:           func(userID int64) (models.User, error) { return models.User{}, nil },
		},
		stubTokenIssuer{
			issueFunc: func(userID int64) (models.Token, error) {
				if userID != 99 {
					t.Fatalf("expected userID 99, got %d", userID)
				}
				return models.Token{AccessToken: "access", RefreshToken: "refresh"}, nil
			},
		},
		stubPasswordHasher{
			hashFunc: func(password string) (string, error) { return "", nil },
			compareFunc: func(hashedPassword, password string) error {
				if hashedPassword != "hashed-password" || password != "plain-password" {
					t.Fatalf("unexpected password compare args: %q %q", hashedPassword, password)
				}
				return nil
			},
		},
	)

	user, token, err := service.Login(forms.LoginForm{Email: "Tester@Example.com", Password: "plain-password"})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if user.ID != 99 {
		t.Fatalf("expected user id 99, got %d", user.ID)
	}
	if token.AccessToken != "access" || token.RefreshToken != "refresh" {
		t.Fatalf("unexpected token response: %+v", token)
	}
}

func TestUserServiceRegisterCreatesUserWithNormalizedEmail(t *testing.T) {
	service := NewUserService(
		stubUserRepository{
			findByEmailFunc: func(email string) (models.User, error) { return models.User{}, nil },
			existsByEmailFunc: func(email string) (bool, error) {
				if email != "tester@example.com" {
					t.Fatalf("expected normalized email in exists check, got %q", email)
				}
				return false, nil
			},
			createFunc: func(name, email, hashedPassword string) (models.User, error) {
				if email != "tester@example.com" {
					t.Fatalf("expected normalized email in create, got %q", email)
				}
				if hashedPassword != "hashed-secret" {
					t.Fatalf("expected hashed password, got %q", hashedPassword)
				}
				return models.User{ID: 7, Email: email, Name: name}, nil
			},
			oneFunc: func(userID int64) (models.User, error) { return models.User{}, nil },
		},
		stubTokenIssuer{issueFunc: func(userID int64) (models.Token, error) { return models.Token{}, nil }},
		stubPasswordHasher{
			hashFunc: func(password string) (string, error) {
				if password != "secret" {
					t.Fatalf("expected raw password, got %q", password)
				}
				return "hashed-secret", nil
			},
			compareFunc: func(hashedPassword, password string) error { return nil },
		},
	)

	user, err := service.Register(forms.RegisterForm{Name: "tester", Email: " Tester@Example.com ", Password: "secret"})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if user.Email != "tester@example.com" {
		t.Fatalf("expected normalized email on created user, got %q", user.Email)
	}
}
