package server

import (
	"github.com/siro-cc/gin-boilerplate/controllers"
	"github.com/gin-gonic/gin"
)

func registerProfileRoutes(v1 *gin.RouterGroup, tokenAuth gin.HandlerFunc, profileController *controllers.ProfileController) {
	v1.GET("/profile", tokenAuth, profileController.Get)
	v1.PUT("/profile", tokenAuth, profileController.Update)
}
