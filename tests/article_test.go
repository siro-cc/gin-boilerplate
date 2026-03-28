//go:build all
// +build all

package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/siro-cc/gin-boilerplate/config"
	"github.com/siro-cc/gin-boilerplate/db"
	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/server"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
)

var (
	testConfig       config.Config
	integrationReady bool
	integrationErr   string

	testEmail    = fmt.Sprintf("test-gin-boilerplate-%d@test.com", time.Now().UnixNano())
	testPassword = "123456"

	accessToken  string
	refreshToken string
	articleID    int
)

func TestMain(m *testing.M) {
	testConfig = config.Default()
	testConfig.App.Env = "TEST"

	if err := godotenv.Load("../.env"); err != nil {
		integrationErr = fmt.Sprintf("failed to load ../.env: %v", err)
	} else {
		cfg, err := config.Load()
		if err != nil {
			integrationErr = err.Error()
		} else {
			testConfig = cfg
			testConfig.App.Env = "TEST"

			if err := db.Init(testConfig); err != nil {
				integrationErr = err.Error()
			} else if err := db.EnsureSchema(); err != nil {
				integrationErr = err.Error()
				_ = db.Close()
			} else if err := db.InitRedis(testConfig); err != nil {
				integrationErr = err.Error()
				_ = db.Close()
			} else {
				integrationReady = true
			}
		}
	}

	exitCode := m.Run()

	if integrationReady {
		_ = deleteUserByEmail(testEmail)
		_ = db.Close()
	}

	os.Exit(exitCode)
}

func SetupRouter() *gin.Engine {
	router, err := server.NewRouter(testConfig, "../public/html/*", "../public")
	if err != nil {
		panic(err)
	}

	return router
}

func requireIntegration(t *testing.T) {
	t.Helper()
	if !integrationReady {
		t.Skipf("integration dependencies unavailable: %s", integrationErr)
	}
}

func setBearerToken(req *http.Request, token string) {
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
}

func TestIntDB(t *testing.T) {
	requireIntegration(t)
}

func TestRegister(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	registerForm := forms.RegisterForm{
		Name:     "testing",
		Email:    strings.ToUpper(testEmail),
		Password: testPassword,
	}

	data, _ := json.Marshal(registerForm)

	req, err := http.NewRequest("POST", "/v1/user/register", bytes.NewBufferString(string(data)))
	req.Header.Set("Content-Type", "application/json")
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)
}

func TestRegisterInvalidEmail(t *testing.T) {
	testRouter := SetupRouter()

	registerForm := forms.RegisterForm{
		Name:     "testing",
		Email:    "invalid@email",
		Password: testPassword,
	}

	data, _ := json.Marshal(registerForm)

	req, err := http.NewRequest("POST", "/v1/user/register", bytes.NewBufferString(string(data)))
	req.Header.Set("Content-Type", "application/json")
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
}

func TestLogin(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	loginForm := forms.LoginForm{
		Email:    testEmail,
		Password: testPassword,
	}

	data, _ := json.Marshal(loginForm)

	req, err := http.NewRequest("POST", "/v1/user/login", bytes.NewBufferString(string(data)))
	req.Header.Set("Content-Type", "application/json")
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	var res struct {
		Message string `json:"message"`
		User    struct {
			CreatedAt int64  `json:"created_at"`
			Email     string `json:"email"`
			ID        int64  `json:"id"`
			Name      string `json:"name"`
			UpdatedAt int64  `json:"updated_at"`
		} `json:"user"`
		Token struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"token"`
	}
	assert.NoError(t, json.Unmarshal(body, &res))

	accessToken = res.Token.AccessToken
	refreshToken = res.Token.RefreshToken

	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Equal(t, testEmail, res.User.Email)
}

func TestInvalidLogin(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	loginForm := forms.LoginForm{
		Email:    "wrong@email.com",
		Password: testPassword,
	}

	data, _ := json.Marshal(loginForm)

	req, err := http.NewRequest("POST", "/v1/user/login", bytes.NewBufferString(string(data)))
	req.Header.Set("Content-Type", "application/json")
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusUnauthorized, resp.Code)
}

func TestCreateArticle(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	form := forms.CreateArticleForm{
		Title:   "Testing article title",
		Content: "Testing article content",
	}

	data, _ := json.Marshal(form)

	req, err := http.NewRequest("POST", "/v1/article", bytes.NewBufferString(string(data)))
	req.Header.Set("Content-Type", "application/json")
	setBearerToken(req, accessToken)
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	var res struct {
		Status int `json:"status"`
		ID     int `json:"id"`
	}
	assert.NoError(t, json.Unmarshal(body, &res))

	articleID = res.ID

	assert.Equal(t, http.StatusOK, resp.Code)
}

func TestCreateInvalidArticle(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	form := forms.CreateArticleForm{
		Title: "Testing article title",
	}

	data, _ := json.Marshal(form)

	req, err := http.NewRequest("POST", "/v1/article", bytes.NewBufferString(string(data)))
	req.Header.Set("Content-Type", "application/json")
	setBearerToken(req, accessToken)
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
}

func TestGetArticle(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	req, err := http.NewRequest("GET", fmt.Sprintf("/v1/article/%d", articleID), nil)
	setBearerToken(req, accessToken)
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)
}

func TestGetInvalidArticle(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	req, err := http.NewRequest("GET", "/v1/article/invalid", nil)
	setBearerToken(req, accessToken)
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestGetArticleNotLoggedin(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	req, err := http.NewRequest("GET", fmt.Sprintf("/v1/article/%d", articleID), nil)
	req.Header.Set("Content-Type", "application/json")
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusUnauthorized, resp.Code)
}

func TestGetArticleUnauthorized(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	req, err := http.NewRequest("GET", fmt.Sprintf("/v1/article/%d", articleID), nil)
	req.Header.Set("Content-Type", "application/json")
	setBearerToken(req, "abc123")
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusUnauthorized, resp.Code)
}

func TestUpdateArticle(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	form := forms.CreateArticleForm{
		Title:   "Testing new article title",
		Content: "Testing new article content",
	}

	data, _ := json.Marshal(form)
	url := fmt.Sprintf("/v1/article/%d", articleID)

	req, err := http.NewRequest("PUT", url, bytes.NewBufferString(string(data)))
	req.Header.Set("Content-Type", "application/json")
	setBearerToken(req, accessToken)
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)
}

func TestDeleteArticle(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	url := fmt.Sprintf("/v1/article/%d", articleID)

	req, err := http.NewRequest("DELETE", url, nil)
	setBearerToken(req, accessToken)
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)
}

func TestRefreshToken(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	tokenForm := forms.Token{
		RefreshToken: refreshToken,
	}

	data, _ := json.Marshal(tokenForm)

	req, err := http.NewRequest("POST", "/v1/token/refresh", bytes.NewBufferString(string(data)))
	req.Header.Set("Content-Type", "application/json")
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)
}

func TestInvalidRefreshToken(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	tokenForm := forms.Token{
		RefreshToken: refreshToken,
	}

	data, _ := json.Marshal(tokenForm)

	req, err := http.NewRequest("POST", "/v1/token/refresh", bytes.NewBufferString(string(data)))
	req.Header.Set("Content-Type", "application/json")
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusUnauthorized, resp.Code)
}

func TestUserLogout(t *testing.T) {
	requireIntegration(t)

	testRouter := SetupRouter()

	req, err := http.NewRequest("GET", "/v1/user/logout", nil)
	setBearerToken(req, accessToken)
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)
}

func TestInvoicePreview(t *testing.T) {
	testRouter := SetupRouter()

	req, err := http.NewRequest("GET", "/v1/invoice", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Contains(t, resp.Header().Get("Content-Type"), "text/html")
	assert.Contains(t, resp.Body.String(), "INV-001")
	assert.Contains(t, resp.Body.String(), "Acme Corp")
}

func TestInvoiceDownload(t *testing.T) {
	testRouter := SetupRouter()

	req, err := http.NewRequest("GET", "/v1/invoice/download", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp := httptest.NewRecorder()
	testRouter.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Equal(t, "application/pdf", resp.Header().Get("Content-Type"))
	assert.Contains(t, resp.Header().Get("Content-Disposition"), "INV-001.pdf")
	assert.True(t, resp.Body.Len() > 0, "PDF body should not be empty")
}

func TestCleanUp(t *testing.T) {
	requireIntegration(t)

	if err := deleteUserByEmail(testEmail); err != nil {
		t.Error(err)
	}
}
