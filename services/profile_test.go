package services

import (
	"testing"

	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/models"
)

type stubProfileRepository struct {
	oneFunc        func(userID int64) (models.User, error)
	updateNameFunc func(userID int64, name string) (models.User, error)
}

func (s stubProfileRepository) One(userID int64) (models.User, error) {
	return s.oneFunc(userID)
}

func (s stubProfileRepository) UpdateName(userID int64, name string) (models.User, error) {
	return s.updateNameFunc(userID, name)
}

func TestProfileServiceGetReturnsProfile(t *testing.T) {
	service := NewProfileService(stubProfileRepository{
		oneFunc: func(userID int64) (models.User, error) {
			if userID != 7 {
				t.Fatalf("expected userID 7, got %d", userID)
			}
			return models.User{ID: userID, Email: "tester@example.com", Name: "tester"}, nil
		},
		updateNameFunc: func(userID int64, name string) (models.User, error) {
			return models.User{}, nil
		},
	})

	profile, err := service.Get(7)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if profile.Name != "tester" {
		t.Fatalf("expected profile name tester, got %q", profile.Name)
	}
}

func TestProfileServiceUpdateDelegatesToRepository(t *testing.T) {
	service := NewProfileService(stubProfileRepository{
		oneFunc: func(userID int64) (models.User, error) { return models.User{}, nil },
		updateNameFunc: func(userID int64, name string) (models.User, error) {
			if userID != 9 {
				t.Fatalf("expected userID 9, got %d", userID)
			}
			if name != "updated name" {
				t.Fatalf("expected updated name, got %q", name)
			}
			return models.User{ID: userID, Name: name, Email: "tester@example.com"}, nil
		},
	})

	profile, err := service.Update(9, forms.UpdateProfileForm{Name: "updated name"})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if profile.Name != "updated name" {
		t.Fatalf("expected updated profile name, got %q", profile.Name)
	}
}
