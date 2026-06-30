package requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"go-base-api/app/helpers"
)

// UpdatePasswordRequest represents the payload for updating a user's password.
type UpdatePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

// ValidateRequest validates the UpdatePasswordRequest struct.
func (input *UpdatePasswordRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		validation.Field(&input.CurrentPassword,
			validation.Required.Error("Current password is required"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
		),
		validation.Field(&input.NewPassword,
			validation.Required.Error("New password is required"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
			validation.Length(6, 0).Error("New password must be at least 6 characters long"),
		),
		validation.Field(&input.ConfirmPassword,
			validation.Required.Error("Confirm password is required"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
			validation.By(func(value interface{}) error {
				if value != input.NewPassword {
					return validation.NewError("validation_password_mismatch", "Confirm password does not match the new password")
				}
				return nil
			}),
		),
	)
}
