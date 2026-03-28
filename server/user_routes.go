package server

import (
	"github.com/siro-cc/gin-boilerplate/controllers"
	"github.com/gin-gonic/gin"
)

func registerUserRoutes(v1 *gin.RouterGroup, tokenAuth gin.HandlerFunc, userController *controllers.UserController) {
	v1.POST("/user/login", userController.Login)
	v1.POST("/user/register", userController.Register)
	v1.GET("/user/logout", tokenAuth, userController.Logout)
}
