package controllers

import (
	"fmt"
	"net/http"

	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/middleware"
	"github.com/siro-cc/gin-boilerplate/models"
	"github.com/siro-cc/gin-boilerplate/services"
	"github.com/gin-gonic/gin"
)

const (
	errorCodeConflict         = "CONFLICT"
	errorCodeInternal         = "INTERNAL_ERROR"
	errorCodeInvalidRequest   = "INVALID_REQUEST"
	errorCodeNotFound         = "NOT_FOUND"
	errorCodeUnauthorized     = "UNAUTHORIZED"
	errorCodeValidationFailed = "VALIDATION_FAILED"
)

func writeBindError(c *gin.Context, err error, messages forms.ValidationMessages) {
	if forms.IsValidationError(err) {
		details := forms.TranslateAll(err, messages)
		message := forms.DefaultMessage
		if len(details) > 0 {
			message = details[0].Message
		}

		writeErrorResponse(c, http.StatusUnprocessableEntity, errorCodeValidationFailed, message, details)
		return
	}

	if forms.IsMalformedRequestError(err) {
		writeErrorResponse(c, http.StatusBadRequest, errorCodeInvalidRequest, "Invalid request body", nil)
		return
	}

	writeErrorResponse(c, http.StatusBadRequest, errorCodeInvalidRequest, "Invalid request", nil)
}

func writePathParamError(c *gin.Context, param string) {
	writeErrorResponse(c, http.StatusBadRequest, errorCodeInvalidRequest, fmt.Sprintf("Invalid %s parameter", param), nil)
}

func writeServiceError(c *gin.Context, err error) {
	switch err {
	case nil:
		return
	case services.ErrEmailAlreadyExists:
		writeErrorResponse(c, http.StatusConflict, errorCodeConflict, err.Error(), nil)
	case services.ErrInvalidLoginDetails:
		writeErrorResponse(c, http.StatusUnauthorized, errorCodeUnauthorized, "Invalid login details", nil)
	case services.ErrNotLoggedIn, services.ErrInvalidAuthorization:
		writeErrorResponse(c, http.StatusUnauthorized, errorCodeUnauthorized, "Please login first", nil)
	case services.ErrResourceNotFound:
		writeErrorResponse(c, http.StatusNotFound, errorCodeNotFound, "Resource not found", nil)
	default:
		writeErrorResponse(c, http.StatusInternalServerError, errorCodeInternal, "Internal server error", nil)
	}
}

func writeErrorResponse(c *gin.Context, status int, code, message string, details []forms.FieldError) {
	requestID, _ := c.Get(middleware.RequestIDContextKey)

	response := struct {
		models.ErrorResponse
		Details []forms.FieldError `json:"details,omitempty"`
	}{
		ErrorResponse: models.ErrorResponse{
			Code:    code,
			Message: message,
		},
		Details: details,
	}

	if id, ok := requestID.(string); ok {
		response.ErrorResponse.RequestID = id
	}

	c.AbortWithStatusJSON(status, response)
}
