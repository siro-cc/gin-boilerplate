package controllers

import (
	"net/http"

	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/models"
	"github.com/siro-cc/gin-boilerplate/services"
	"github.com/gin-gonic/gin"
)

var _ models.User

// ProfileController handles authenticated profile endpoints.
type ProfileController struct {
	profileService services.ProfileService
}

// NewProfileController creates a profile controller.
func NewProfileController(profileService services.ProfileService) *ProfileController {
	return &ProfileController{profileService: profileService}
}

// Get Profile godoc
// @Summary Get current user profile
// @Schemes
// @Description Returns the currently authenticated user's profile
// @Tags Profile
// @Accept json
// @Produce json
// @Success 200 {object} models.ProfileResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /profile [get]
func (ctrl *ProfileController) Get(c *gin.Context) {
	profile, err := ctrl.profileService.Get(getUserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"profile": profile})
}

// Update Profile godoc
// @Summary Update current user profile
// @Schemes
// @Description Updates the currently authenticated user's profile
// @Tags Profile
// @Accept json
// @Produce json
// @Param profile body forms.UpdateProfileForm true "Profile"
// @Success 200 {object} models.ProfileUpdateResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 422 {object} models.ValidationErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /profile [put]
func (ctrl *ProfileController) Update(c *gin.Context) {
	var form forms.UpdateProfileForm

	if validationErr := c.ShouldBindJSON(&form); validationErr != nil {
		writeBindError(c, validationErr, forms.ProfileMessages)
		return
	}

	profile, err := ctrl.profileService.Update(getUserID(c), form)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile updated", "profile": profile})
}
