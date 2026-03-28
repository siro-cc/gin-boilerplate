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
	"testing"
	"time"

	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/stretchr/testify/assert"
)

func TestProfileFeatureTemplate(t *testing.T) {
	requireIntegration(t)

	router := SetupRouter()
	email := fmt.Sprintf("profile-template-%d@test.com", time.Now().UnixNano())

	defer func() {
		_ = deleteUserByEmail(email)
	}()

	registerForm := forms.RegisterForm{
		Name:     "profile tester",
		Email:    email,
		Password: "123456",
	}

	registerBody, _ := json.Marshal(registerForm)
	registerReq, err := http.NewRequest("POST", "/v1/user/register", bytes.NewBuffer(registerBody))
	if err != nil {
		t.Fatal(err)
	}
	registerReq.Header.Set("Content-Type", "application/json")

	registerResp := httptest.NewRecorder()
	router.ServeHTTP(registerResp, registerReq)
	assert.Equal(t, http.StatusOK, registerResp.Code)

	loginForm := forms.LoginForm{
		Email:    email,
		Password: "123456",
	}

	loginBody, _ := json.Marshal(loginForm)
	loginReq, err := http.NewRequest("POST", "/v1/user/login", bytes.NewBuffer(loginBody))
	if err != nil {
		t.Fatal(err)
	}
	loginReq.Header.Set("Content-Type", "application/json")

	loginResp := httptest.NewRecorder()
	router.ServeHTTP(loginResp, loginReq)
	assert.Equal(t, http.StatusOK, loginResp.Code)

	var loginResult struct {
		Token struct {
			AccessToken string `json:"access_token"`
		} `json:"token"`
	}
	assert.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &loginResult))

	getProfileReq, err := http.NewRequest("GET", "/v1/profile", nil)
	if err != nil {
		t.Fatal(err)
	}
	setBearerToken(getProfileReq, loginResult.Token.AccessToken)

	getProfileResp := httptest.NewRecorder()
	router.ServeHTTP(getProfileResp, getProfileReq)
	assert.Equal(t, http.StatusOK, getProfileResp.Code)
	assert.Contains(t, getProfileResp.Body.String(), "profile tester")

	updateBody := []byte(`{"name":"updated tester"}`)
	updateReq, err := http.NewRequest("PUT", "/v1/profile", bytes.NewBuffer(updateBody))
	if err != nil {
		t.Fatal(err)
	}
	updateReq.Header.Set("Content-Type", "application/json")
	setBearerToken(updateReq, loginResult.Token.AccessToken)

	updateResp := httptest.NewRecorder()
	router.ServeHTTP(updateResp, updateReq)
	assert.Equal(t, http.StatusOK, updateResp.Code)

	getUpdatedProfileReq, err := http.NewRequest("GET", "/v1/profile", nil)
	if err != nil {
		t.Fatal(err)
	}
	setBearerToken(getUpdatedProfileReq, loginResult.Token.AccessToken)

	getUpdatedProfileResp := httptest.NewRecorder()
	router.ServeHTTP(getUpdatedProfileResp, getUpdatedProfileReq)
	assert.Equal(t, http.StatusOK, getUpdatedProfileResp.Code)

	body, err := io.ReadAll(getUpdatedProfileResp.Body)
	if err != nil {
		t.Fatal(err)
	}
	assert.Contains(t, string(body), "updated tester")
}
