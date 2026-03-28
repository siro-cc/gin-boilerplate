package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/models"
	"github.com/siro-cc/gin-boilerplate/services"
	"github.com/gin-gonic/gin"
)

type mockUserService struct {
	loginFunc    func(form forms.LoginForm) (models.User, models.Token, error)
	registerFunc func(form forms.RegisterForm) (models.User, error)
	oneFunc      func(userID int64) (models.User, error)
}

func (m mockUserService) Login(form forms.LoginForm) (models.User, models.Token, error) {
	if m.loginFunc == nil {
		return models.User{}, models.Token{}, nil
	}
	return m.loginFunc(form)
}

func (m mockUserService) Register(form forms.RegisterForm) (models.User, error) {
	if m.registerFunc == nil {
		return models.User{}, nil
	}
	return m.registerFunc(form)
}

func (m mockUserService) One(userID int64) (models.User, error) {
	if m.oneFunc == nil {
		return models.User{}, nil
	}
	return m.oneFunc(userID)
}

type mockAuthService struct {
	issueFunc               func(userID int64) (models.Token, error)
	authenticateRequestFunc func(r *http.Request) (int64, error)
	logoutFunc              func(r *http.Request) error
	refreshTokenFunc        func(refreshToken string) (models.AuthResponse, error)
}

func (m mockAuthService) Issue(userID int64) (models.Token, error) {
	if m.issueFunc == nil {
		return models.Token{}, nil
	}
	return m.issueFunc(userID)
}

func (m mockAuthService) AuthenticateRequest(r *http.Request) (int64, error) {
	if m.authenticateRequestFunc == nil {
		return 0, nil
	}
	return m.authenticateRequestFunc(r)
}

func (m mockAuthService) Logout(r *http.Request) error {
	if m.logoutFunc == nil {
		return nil
	}
	return m.logoutFunc(r)
}

func (m mockAuthService) RefreshToken(refreshToken string) (models.AuthResponse, error) {
	if m.refreshTokenFunc == nil {
		return models.AuthResponse{}, nil
	}
	return m.refreshTokenFunc(refreshToken)
}

func TestUserControllerLoginSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/v1/user/login", bytes.NewBufferString(`{"email":"tester@example.com","password":"secret"}`))
	context.Request.Header.Set("Content-Type", "application/json")

	controller := NewUserController(
		mockUserService{
			loginFunc: func(form forms.LoginForm) (models.User, models.Token, error) {
				return models.User{ID: 1, Email: form.Email, Name: "tester"}, models.Token{AccessToken: "access", RefreshToken: "refresh"}, nil
			},
			registerFunc: func(form forms.RegisterForm) (models.User, error) { return models.User{}, nil },
			oneFunc:      func(userID int64) (models.User, error) { return models.User{}, nil },
		},
		mockAuthService{},
	)

	controller.Login(context)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestUserControllerLogoutMapsNotLoggedInErrorToUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/v1/user/logout", nil)

	controller := NewUserController(
		mockUserService{},
		mockAuthService{
			logoutFunc: func(r *http.Request) error { return services.ErrNotLoggedIn },
		},
	)

	controller.Logout(context)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestAuthControllerRefreshMapsInvalidAuthorizationToUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/v1/token/refresh", bytes.NewBufferString(`{"refresh_token":"bad-token"}`))
	context.Request.Header.Set("Content-Type", "application/json")

	controller := NewAuthController(
		mockAuthService{
			refreshTokenFunc: func(refreshToken string) (models.AuthResponse, error) {
				return models.AuthResponse{}, services.ErrInvalidAuthorization
			},
		},
	)

	controller.Refresh(context)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestArticleControllerRejectsInvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/v1/article/invalid", nil)
	context.Params = gin.Params{{Key: "id", Value: "invalid"}}
	context.Set("userID", int64(1))

	controller := NewArticleController(mockArticleService{})
	controller.One(context)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestUserControllerRegisterValidationFailureUsesUnifiedErrorShape(t *testing.T) {
	gin.SetMode(gin.TestMode)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/v1/user/register", bytes.NewBufferString(`{"name":"ab","email":"bad-email","password":"pw"}`))
	context.Request.Header.Set("Content-Type", "application/json")

	controller := NewUserController(mockUserService{}, mockAuthService{})
	controller.Register(context)

	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status %d, got %d", http.StatusUnprocessableEntity, recorder.Code)
	}

	var payload struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.Code != "VALIDATION_FAILED" {
		t.Fatalf("expected VALIDATION_FAILED, got %q", payload.Code)
	}
}

type mockArticleService struct{}

func (mockArticleService) Create(userID int64, form forms.CreateArticleForm) (int64, error) {
	return 0, nil
}

func (mockArticleService) All(userID int64) ([]models.Result, error) {
	return nil, nil
}

func (mockArticleService) One(userID, id int64) (models.Article, error) {
	return models.Article{}, services.ErrResourceNotFound
}

func (mockArticleService) Update(userID, id int64, form forms.CreateArticleForm) error {
	return nil
}

func (mockArticleService) Delete(userID, id int64) error {
	return nil
}
