package controllers

import (
	"net/http"
	"strconv"

	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/models"
	"github.com/siro-cc/gin-boilerplate/services"
	"github.com/gin-gonic/gin"
)

var (
	_ models.AllArticleResponse
	_ models.OneArticleResponse
)

// ArticleController handles article routes.
type ArticleController struct {
	articleService services.ArticleService
}

// NewArticleController creates an article controller.
func NewArticleController(articleService services.ArticleService) *ArticleController {
	return &ArticleController{articleService: articleService}
}

// Create Article godoc
// @Summary Create Article example
// @Schemes
// @Description Create Article example
// @Tags Article
// @Accept json
// @Produce json
// @Param article body forms.CreateArticleForm true "Article"
// @Success      200  {object}  models.ArticleCreatedResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      422  {object}  models.ValidationErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router /article [post]
func (ctrl *ArticleController) Create(c *gin.Context) {
	userID := getUserID(c)

	var form forms.CreateArticleForm
	if validationErr := c.ShouldBindJSON(&form); validationErr != nil {
		writeBindError(c, validationErr, forms.ArticleMessages)
		return
	}

	id, err := ctrl.articleService.Create(userID, form)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Article created", "id": id})
}

// Get All Articles godoc
// @Summary Get All Articles example
// @Schemes
// @Description Get All Articles example
// @Tags Article
// @Accept json
// @Produce json
// @Success      200  {object}  models.AllArticleResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router /articles [GET]
func (ctrl *ArticleController) All(c *gin.Context) {
	userID := getUserID(c)

	results, err := ctrl.articleService.All(userID)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"results": results})
}

// Get One Article godoc
// @Summary Get One Article example
// @Schemes
// @Description One All Article example
// @Tags Article
// @Accept json
// @Produce json
// @Param        id   path      int  true  "Article ID"
// @Success      200  {object}  models.OneArticleResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router /article/{id} [GET]
func (ctrl *ArticleController) One(c *gin.Context) {
	userID := getUserID(c)

	getID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if getID == 0 || err != nil {
		writePathParamError(c, "id")
		return
	}

	data, err := ctrl.articleService.One(userID, getID)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}

// Update Article godoc
// @Summary Update Article example
// @Schemes
// @Description Update Article example
// @Tags Article
// @Accept json
// @Produce json
// @Param        id       path      int                      true  "Article ID"
// @Param article body forms.CreateArticleForm true "Article"
// @Success      200  {object}  models.MessageResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      422  {object}  models.ValidationErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router /article/{id} [PUT]
func (ctrl *ArticleController) Update(c *gin.Context) {
	userID := getUserID(c)

	getID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if getID == 0 || err != nil {
		writePathParamError(c, "id")
		return
	}

	var form forms.CreateArticleForm
	if validationErr := c.ShouldBindJSON(&form); validationErr != nil {
		writeBindError(c, validationErr, forms.ArticleMessages)
		return
	}

	if err := ctrl.articleService.Update(userID, getID, form); err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Article updated"})
}

// Delete Article godoc
// @Summary Delete Article example
// @Schemes
// @Description Delete Article example
// @Tags Article
// @Accept json
// @Produce json
// @Param        id   path      int  true  "Article ID"
// @Success      200  {object}  models.MessageResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router /article/{id} [DELETE]
func (ctrl *ArticleController) Delete(c *gin.Context) {
	userID := getUserID(c)

	getID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if getID == 0 || err != nil {
		writePathParamError(c, "id")
		return
	}

	if err := ctrl.articleService.Delete(userID, getID); err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Article deleted"})
}
