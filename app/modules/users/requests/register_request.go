package requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"go-base-api/app/helpers"
)

// RegisterUserRequest represents the payload for users registration.
type RegisterUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// ValidateRequest applies validation rules to the RegisterUserRequest struct.
func (input *RegisterUserRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		validation.Field(
			&input.Name,
			validation.Required.Error("Name is required"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			})),
		validation.Field(
			&input.Email,
			validation.Required.Error("Email is required"),
			is.Email.Error("Invalid email format"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
		),
		validation.Field(
			&input.Password,
			validation.Required.Error("Password is required"),
			validation.Length(6, 0).Error("Password must be at least 6 characters long"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
		),
	)
}
