package forms

// UpdateProfileForm validates the authenticated user's profile update request.
type UpdateProfileForm struct {
	Name string `form:"name" json:"name" binding:"required,min=3,max=20,fullName"`
}

// ProfileMessages defines validation messages for profile updates.
var ProfileMessages = ValidationMessages{
	"Name": {
		"required": "Please enter your name",
		"min":      "Your name should be between 3 to 20 characters",
		"max":      "Your name should be between 3 to 20 characters",
		"fullName": "Name should not include any special characters or numbers",
	},
}
