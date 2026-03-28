package middleware

import (
	"net/http"

	"github.com/siro-cc/gin-boilerplate/models"
	"github.com/siro-cc/gin-boilerplate/services"
	"github.com/gin-gonic/gin"
)

// UserIDContextKey stores the authenticated user id on the request context.
const UserIDContextKey = "userID"

// TokenAuth validates the JWT access token and sets userID in the context.
func TokenAuth(authService services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := authService.AuthenticateRequest(c.Request)
		if err != nil {
			requestID, _ := c.Get(RequestIDContextKey)
			response := models.ErrorResponse{
				Code:    "UNAUTHORIZED",
				Message: "Please login first",
			}
			if id, ok := requestID.(string); ok {
				response.RequestID = id
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, response)
			return
		}

		c.Set(UserIDContextKey, userID)
		c.Next()
	}
}
