package controllers

import (
	"net/http"

	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/models"
	"github.com/siro-cc/gin-boilerplate/services"
	"github.com/gin-gonic/gin"
)

var (
	_ models.AuthResponse
	_ models.MessageResponse
)

// AuthController handles auth routes.
type AuthController struct {
	authService services.AuthService
}

// NewAuthController creates an auth controller.
func NewAuthController(authService services.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

// Refresh Token godoc
// @Summary Refresh Token example
// @Schemes
// @Description Refresh Token example
// @Tags Auth
// @Accept json
// @Produce json
// @Param auth body forms.Token true "Auth"
// @Success      200  {object}  models.AuthResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      422  {object}  models.ValidationErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router /token/refresh [POST]
func (ctl *AuthController) Refresh(c *gin.Context) {
	var tokenForm forms.Token

	if err := c.ShouldBindJSON(&tokenForm); err != nil {
		writeBindError(c, err, forms.TokenMessages)
		return
	}

	tokens, err := ctl.authService.RefreshToken(tokenForm.RefreshToken)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, tokens)
}
