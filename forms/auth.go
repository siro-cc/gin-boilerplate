package forms

// Token ...
type Token struct {
	RefreshToken string `form:"refresh_token" json:"refresh_token" binding:"required"`
}

// TokenMessages defines validation error messages for token refresh requests.
var TokenMessages = ValidationMessages{
	"RefreshToken": {
		"required": "Please provide a refresh token",
	},
}
