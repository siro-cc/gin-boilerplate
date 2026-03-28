package services

import (
	"errors"
	"net/http"

	"github.com/siro-cc/gin-boilerplate/models"
)

var (
	ErrEmailAlreadyExists     = errors.New("email already exists")
	ErrInvalidLoginDetails    = errors.New("invalid login details")
	ErrNotLoggedIn            = errors.New("user not logged in")
	ErrInvalidAuthorization   = errors.New("invalid authorization")
	ErrResourceNotFound       = errors.New("resource not found")
	ErrTokenIssuanceFailed    = errors.New("token issuance failed")
	ErrUnexpectedServiceState = errors.New("something went wrong, please try again later")
)

// TokenManager creates and validates JWT payloads.
type TokenManager interface {
	CreateToken(userID int64) (*models.TokenDetails, error)
	ExtractTokenMetadata(r *http.Request) (*models.AccessDetails, error)
	ParseRefreshToken(refreshToken string) (string, int64, error)
}

// AuthStore persists token metadata.
type AuthStore interface {
	CreateAuth(userID int64, td *models.TokenDetails) error
	FetchAuth(authD *models.AccessDetails) (int64, error)
	DeleteAuth(givenUUID string) (int64, error)
}

// TokenIssuer issues access and refresh tokens for a user.
type TokenIssuer interface {
	Issue(userID int64) (models.Token, error)
}

// AuthService handles token lifecycle and request authentication.
type AuthService interface {
	TokenIssuer
	AuthenticateRequest(r *http.Request) (int64, error)
	Logout(r *http.Request) error
	RefreshToken(refreshToken string) (models.AuthResponse, error)
}

type authService struct {
	tokenManager TokenManager
	store        AuthStore
}

// NewAuthService creates an auth service implementation.
func NewAuthService(tokenManager TokenManager, store AuthStore) AuthService {
	return &authService{
		tokenManager: tokenManager,
		store:        store,
	}
}

func (s *authService) Issue(userID int64) (models.Token, error) {
	tokenDetails, err := s.tokenManager.CreateToken(userID)
	if err != nil {
		return models.Token{}, ErrTokenIssuanceFailed
	}

	if err := s.store.CreateAuth(userID, tokenDetails); err != nil {
		return models.Token{}, ErrTokenIssuanceFailed
	}

	return models.Token{
		AccessToken:  tokenDetails.AccessToken,
		RefreshToken: tokenDetails.RefreshToken,
	}, nil
}

func (s *authService) AuthenticateRequest(r *http.Request) (int64, error) {
	tokenAuth, err := s.tokenManager.ExtractTokenMetadata(r)
	if err != nil {
		return 0, ErrInvalidAuthorization
	}

	userID, err := s.store.FetchAuth(tokenAuth)
	if err != nil {
		return 0, ErrInvalidAuthorization
	}

	return userID, nil
}

func (s *authService) Logout(r *http.Request) error {
	tokenAuth, err := s.tokenManager.ExtractTokenMetadata(r)
	if err != nil {
		return ErrNotLoggedIn
	}

	deleted, err := s.store.DeleteAuth(tokenAuth.AccessUUID)
	if err != nil || deleted == 0 {
		return ErrInvalidAuthorization
	}

	return nil
}

func (s *authService) RefreshToken(refreshToken string) (models.AuthResponse, error) {
	refreshUUID, userID, err := s.tokenManager.ParseRefreshToken(refreshToken)
	if err != nil {
		return models.AuthResponse{}, ErrInvalidAuthorization
	}

	deleted, err := s.store.DeleteAuth(refreshUUID)
	if err != nil || deleted == 0 {
		return models.AuthResponse{}, ErrInvalidAuthorization
	}

	tokens, err := s.Issue(userID)
	if err != nil {
		return models.AuthResponse{}, err
	}

	return models.AuthResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}, nil
}
