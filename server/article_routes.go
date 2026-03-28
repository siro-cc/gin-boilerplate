package server

import (
	"github.com/siro-cc/gin-boilerplate/controllers"
	"github.com/gin-gonic/gin"
)

func registerArticleRoutes(v1 *gin.RouterGroup, tokenAuth gin.HandlerFunc, articleController *controllers.ArticleController) {
	v1.POST("/article", tokenAuth, articleController.Create)
	v1.GET("/articles", tokenAuth, articleController.All)
	v1.GET("/article/:id", tokenAuth, articleController.One)
	v1.PUT("/article/:id", tokenAuth, articleController.Update)
	v1.DELETE("/article/:id", tokenAuth, articleController.Delete)
}
