package controllers

import (
	"net/http"

	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/middleware"
	"github.com/siro-cc/gin-boilerplate/models"
	"github.com/siro-cc/gin-boilerplate/services"
	"github.com/gin-gonic/gin"
)

var (
	_ models.UserLoginResponse
	_ models.MessageResponse
)

// UserController handles user routes.
type UserController struct {
	userService services.UserService
	authService services.AuthService
}

// NewUserController creates a user controller.
func NewUserController(userService services.UserService, authService services.AuthService) *UserController {
	return &UserController{
		userService: userService,
		authService: authService,
	}
}

func getUserID(c *gin.Context) int64 {
	return c.MustGet(middleware.UserIDContextKey).(int64)
}

// Login User godoc
// @Summary Login User example
// @Schemes
// @Description Login User example
// @Tags User
// @Accept json
// @Produce json
// @Param article body forms.LoginForm true "User"
// @Success      200  {object}  models.UserLoginResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      422  {object}  models.ValidationErrorResponse
// @Router /user/login [post]
func (ctrl *UserController) Login(c *gin.Context) {
	var loginForm forms.LoginForm

	if validationErr := c.ShouldBindJSON(&loginForm); validationErr != nil {
		writeBindError(c, validationErr, forms.LoginMessages)
		return
	}

	user, token, err := ctrl.userService.Login(loginForm)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully logged in", "user": user, "token": token})
}

// Register User godoc
// @Summary Register User example
// @Schemes
// @Description Register User example
// @Tags User
// @Accept json
// @Produce json
// @Param article body forms.RegisterForm true "User"
// @Success      200  {object}  models.UserRegisterResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      409  {object}  models.ErrorResponse
// @Failure      422  {object}  models.ValidationErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router /user/register [post]
func (ctrl *UserController) Register(c *gin.Context) {
	var registerForm forms.RegisterForm

	if validationErr := c.ShouldBindJSON(&registerForm); validationErr != nil {
		writeBindError(c, validationErr, forms.RegisterMessages)
		return
	}

	user, err := ctrl.userService.Register(registerForm)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully registered", "user": user})
}

// Logout User godoc
// @Summary Logout User example
// @Schemes
// @Description Logout User example
// @Tags User
// @Accept json
// @Produce json
// @Success      200  {object}  models.MessageResponse
// @Failure      401  {object}  models.ErrorResponse
// @Router /user/logout [GET]
func (ctrl *UserController) Logout(c *gin.Context) {
	if err := ctrl.authService.Logout(c.Request); err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully logged out"})
}
