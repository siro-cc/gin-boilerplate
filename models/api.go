package models

// ErrorDetail documents one invalid field in a validation response.
type ErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ErrorResponse documents the standard API error shape.
type ErrorResponse struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

// ValidationErrorResponse documents validation errors with field details.
type ValidationErrorResponse struct {
	Code      string        `json:"code"`
	Message   string        `json:"message"`
	RequestID string        `json:"request_id,omitempty"`
	Details   []ErrorDetail `json:"details,omitempty"`
}

// UserRegisterResponse documents the registration response.
type UserRegisterResponse struct {
	Message string `json:"message"`
	User    User   `json:"user"`
}

// ProfileResponse documents the current-user profile response.
type ProfileResponse struct {
	Profile User `json:"profile"`
}

// ProfileUpdateResponse documents the profile update response.
type ProfileUpdateResponse struct {
	Message string `json:"message"`
	Profile User   `json:"profile"`
}

// ArticleCreatedResponse documents the article create response.
type ArticleCreatedResponse struct {
	ID      int64  `json:"id"`
	Message string `json:"message"`
}
