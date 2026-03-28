package services

import (
	"database/sql"
	"errors"

	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/models"
)

// ProfileRepository persists profile changes.
type ProfileRepository interface {
	One(userID int64) (models.User, error)
	UpdateName(userID int64, name string) (models.User, error)
}

// ProfileService handles authenticated profile reads and updates.
type ProfileService interface {
	Get(userID int64) (models.User, error)
	Update(userID int64, form forms.UpdateProfileForm) (models.User, error)
}

type profileService struct {
	profiles ProfileRepository
}

// NewProfileService creates a profile service implementation.
func NewProfileService(profiles ProfileRepository) ProfileService {
	return &profileService{profiles: profiles}
}

func (s *profileService) Get(userID int64) (models.User, error) {
	profile, err := s.profiles.One(userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, ErrResourceNotFound
		}
		return models.User{}, ErrUnexpectedServiceState
	}

	return profile, nil
}

func (s *profileService) Update(userID int64, form forms.UpdateProfileForm) (models.User, error) {
	profile, err := s.profiles.UpdateName(userID, form.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, ErrResourceNotFound
		}
		return models.User{}, ErrUnexpectedServiceState
	}

	return profile, nil
}
