package server

import (
	"github.com/siro-cc/gin-boilerplate/controllers"
	"github.com/gin-gonic/gin"
)

func registerAuthRoutes(v1 *gin.RouterGroup, authController *controllers.AuthController) {
	v1.POST("/token/refresh", authController.Refresh)
}
