package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	uuid "github.com/google/uuid"
)

const requestIDHeader = "X-Request-Id"
const RequestIDContextKey = "request_id"

// RequestID attaches a unique ID to each request via the X-Request-Id header.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := strings.TrimSpace(c.GetHeader(requestIDHeader))
		if requestID == "" {
			requestID = uuid.NewString()
		}

		c.Set(RequestIDContextKey, requestID)
		c.Writer.Header().Set(requestIDHeader, requestID)
		c.Next()
	}
}
