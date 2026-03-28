package forms

import (
	"encoding/json"
	"errors"
	"io"

	"github.com/go-playground/validator/v10"
)

// ValidationMessages maps struct field names to per-tag error messages.
type ValidationMessages map[string]map[string]string

// FieldError describes one invalid request field.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// DefaultMessage is returned when no specific message is configured.
const DefaultMessage = "Something went wrong, please try again later"

// Translate converts a validation error into a user-friendly string
// using the provided message map. Returns the first matched field error.
func Translate(err error, messages ValidationMessages) string {
	if _, ok := err.(*json.UnmarshalTypeError); ok {
		return DefaultMessage
	}

	switch err.(type) {
	case validator.ValidationErrors:
		for _, e := range err.(validator.ValidationErrors) {
			if fieldMessages, ok := messages[e.Field()]; ok {
				if msg, ok := fieldMessages[e.Tag()]; ok {
					return msg
				}
				if msg, ok := fieldMessages["default"]; ok {
					return msg
				}
			}
		}
	default:
		return "Invalid request"
	}

	return DefaultMessage
}

// TranslateAll converts validation errors into field-level messages.
func TranslateAll(err error, messages ValidationMessages) []FieldError {
	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return nil
	}

	results := make([]FieldError, 0, len(validationErrors))
	for _, fieldErr := range validationErrors {
		results = append(results, FieldError{
			Field:   fieldErr.Field(),
			Message: messageForFieldError(fieldErr, messages),
		})
	}

	return results
}

// IsValidationError reports whether the error came from validator rules.
func IsValidationError(err error) bool {
	_, ok := err.(validator.ValidationErrors)
	return ok
}

// IsMalformedRequestError reports whether the request body could not be parsed.
func IsMalformedRequestError(err error) bool {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError

	return errors.As(err, &syntaxErr) || errors.As(err, &typeErr) || errors.Is(err, io.EOF)
}

func messageForFieldError(fieldErr validator.FieldError, messages ValidationMessages) string {
	if fieldMessages, ok := messages[fieldErr.Field()]; ok {
		if msg, ok := fieldMessages[fieldErr.Tag()]; ok {
			return msg
		}
		if msg, ok := fieldMessages["default"]; ok {
			return msg
		}
	}

	return DefaultMessage
}
