package services

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/siro-cc/gin-boilerplate/models"
)

type stubAuthStore struct {
	createAuthFunc func(userID int64, td *models.TokenDetails) error
	fetchAuthFunc  func(authD *models.AccessDetails) (int64, error)
	deleteAuthFunc func(givenUUID string) (int64, error)
}

func (s stubAuthStore) CreateAuth(userID int64, td *models.TokenDetails) error {
	return s.createAuthFunc(userID, td)
}

func (s stubAuthStore) FetchAuth(authD *models.AccessDetails) (int64, error) {
	return s.fetchAuthFunc(authD)
}

func (s stubAuthStore) DeleteAuth(givenUUID string) (int64, error) {
	return s.deleteAuthFunc(givenUUID)
}

func TestAuthServiceRefreshTokenReturnsNewTokens(t *testing.T) {
	service := NewAuthService(
		tokenManagerStub{
			createTokenFunc: func(userID int64) (*models.TokenDetails, error) {
				return &models.TokenDetails{
					AccessToken:  "access",
					RefreshToken: "refresh",
					AccessUUID:   "access-uuid",
					RefreshUUID:  "refresh-uuid",
					AtExpires:    10,
					RtExpires:    20,
				}, nil
			},
			parseRefreshTokenFunc: func(refreshToken string) (string, int64, error) {
				if refreshToken != "old-refresh-token" {
					t.Fatalf("unexpected refresh token %q", refreshToken)
				}
				return "old-refresh-uuid", 42, nil
			},
			extractTokenMetadataFunc: func(r *http.Request) (*models.AccessDetails, error) { return nil, nil },
		},
		stubAuthStore{
			createAuthFunc: func(userID int64, td *models.TokenDetails) error {
				if userID != 42 {
					t.Fatalf("expected userID 42, got %d", userID)
				}
				return nil
			},
			fetchAuthFunc: func(authD *models.AccessDetails) (int64, error) { return 0, nil },
			deleteAuthFunc: func(givenUUID string) (int64, error) {
				if givenUUID != "old-refresh-uuid" {
					t.Fatalf("unexpected UUID %q", givenUUID)
				}
				return 1, nil
			},
		},
	)

	response, err := service.RefreshToken("old-refresh-token")
	if err != nil {
		t.Fatalf("RefreshToken() error = %v", err)
	}
	if response.AccessToken != "access" || response.RefreshToken != "refresh" {
		t.Fatalf("unexpected refresh response: %+v", response)
	}
}

func TestAuthServiceLogoutReturnsNotLoggedInWhenTokenIsMissing(t *testing.T) {
	service := NewAuthService(
		tokenManagerStub{
			createTokenFunc:       func(userID int64) (*models.TokenDetails, error) { return nil, nil },
			parseRefreshTokenFunc: func(refreshToken string) (string, int64, error) { return "", 0, nil },
			extractTokenMetadataFunc: func(r *http.Request) (*models.AccessDetails, error) {
				return nil, errors.New("missing token")
			},
		},
		stubAuthStore{
			createAuthFunc: func(userID int64, td *models.TokenDetails) error { return nil },
			fetchAuthFunc:  func(authD *models.AccessDetails) (int64, error) { return 0, nil },
			deleteAuthFunc: func(givenUUID string) (int64, error) { return 0, nil },
		},
	)

	req := httptest.NewRequest("GET", "/v1/user/logout", nil)
	err := service.Logout(req)
	if !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("expected ErrNotLoggedIn, got %v", err)
	}
}

type tokenManagerStub struct {
	createTokenFunc          func(userID int64) (*models.TokenDetails, error)
	extractTokenMetadataFunc func(r *http.Request) (*models.AccessDetails, error)
	parseRefreshTokenFunc    func(refreshToken string) (string, int64, error)
}

func (s tokenManagerStub) CreateToken(userID int64) (*models.TokenDetails, error) {
	return s.createTokenFunc(userID)
}

func (s tokenManagerStub) ExtractTokenMetadata(r *http.Request) (*models.AccessDetails, error) {
	return s.extractTokenMetadataFunc(r)
}

func (s tokenManagerStub) ParseRefreshToken(refreshToken string) (string, int64, error) {
	return s.parseRefreshTokenFunc(refreshToken)
}
