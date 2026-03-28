package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/siro-cc/gin-boilerplate/models"
	"github.com/gin-gonic/gin"
)

type authServiceMock struct {
	issueFunc               func(userID int64) (models.Token, error)
	authenticateRequestFunc func(r *http.Request) (int64, error)
	logoutFunc              func(r *http.Request) error
	refreshTokenFunc        func(refreshToken string) (models.AuthResponse, error)
}

func (m authServiceMock) Issue(userID int64) (models.Token, error) {
	if m.issueFunc == nil {
		return models.Token{}, nil
	}
	return m.issueFunc(userID)
}

func (m authServiceMock) AuthenticateRequest(r *http.Request) (int64, error) {
	if m.authenticateRequestFunc == nil {
		return 0, nil
	}
	return m.authenticateRequestFunc(r)
}

func (m authServiceMock) Logout(r *http.Request) error {
	if m.logoutFunc == nil {
		return nil
	}
	return m.logoutFunc(r)
}

func (m authServiceMock) RefreshToken(refreshToken string) (models.AuthResponse, error) {
	if m.refreshTokenFunc == nil {
		return models.AuthResponse{}, nil
	}
	return m.refreshTokenFunc(refreshToken)
}

func TestTokenAuthSetsUserIDOnContext(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(TokenAuth(authServiceMock{
		authenticateRequestFunc: func(r *http.Request) (int64, error) { return 88, nil },
	}))
	router.GET("/protected", func(c *gin.Context) {
		userID := c.MustGet(UserIDContextKey).(int64)
		c.JSON(http.StatusOK, gin.H{"user_id": userID})
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.Code)
	}
}

func TestTokenAuthRejectsUnauthorizedRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(TokenAuth(authServiceMock{
		authenticateRequestFunc: func(r *http.Request) (int64, error) { return 0, errors.New("unauthorized") },
	}))
	router.GET("/protected", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, resp.Code)
	}
}
