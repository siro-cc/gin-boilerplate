package controllers

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/models"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type mockProfileService struct {
	getFunc    func(userID int64) (models.User, error)
	updateFunc func(userID int64, form forms.UpdateProfileForm) (models.User, error)
}

func (m mockProfileService) Get(userID int64) (models.User, error) {
	return m.getFunc(userID)
}

func (m mockProfileService) Update(userID int64, form forms.UpdateProfileForm) (models.User, error) {
	return m.updateFunc(userID, form)
}

func TestProfileControllerGetSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	binding.Validator = new(forms.DefaultValidator)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/v1/profile", nil)
	context.Set("userID", int64(3))

	controller := NewProfileController(mockProfileService{
		getFunc: func(userID int64) (models.User, error) {
			if userID != 3 {
				t.Fatalf("expected userID 3, got %d", userID)
			}
			return models.User{ID: 3, Name: "tester", Email: "tester@example.com"}, nil
		},
		updateFunc: func(userID int64, form forms.UpdateProfileForm) (models.User, error) {
			return models.User{}, nil
		},
	})

	controller.Get(context)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestProfileControllerUpdateValidationFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	binding.Validator = new(forms.DefaultValidator)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPut, "/v1/profile", bytes.NewBufferString(`{"name":"a"}`))
	context.Request.Header.Set("Content-Type", "application/json")
	context.Set("userID", int64(3))

	controller := NewProfileController(mockProfileService{
		getFunc: func(userID int64) (models.User, error) { return models.User{}, nil },
		updateFunc: func(userID int64, form forms.UpdateProfileForm) (models.User, error) {
			t.Fatal("update should not be called for invalid payload")
			return models.User{}, nil
		},
	})

	controller.Update(context)

	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status %d, got %d", http.StatusUnprocessableEntity, recorder.Code)
	}
}

func TestProfileControllerUpdateFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	binding.Validator = new(forms.DefaultValidator)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPut, "/v1/profile", bytes.NewBufferString(`{"name":"updated name"}`))
	context.Request.Header.Set("Content-Type", "application/json")
	context.Set("userID", int64(3))

	controller := NewProfileController(mockProfileService{
		getFunc: func(userID int64) (models.User, error) { return models.User{}, nil },
		updateFunc: func(userID int64, form forms.UpdateProfileForm) (models.User, error) {
			return models.User{}, errors.New("boom")
		},
	})

	controller.Update(context)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, recorder.Code)
	}
}
