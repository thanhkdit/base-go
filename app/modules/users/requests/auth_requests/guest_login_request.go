package auth_requests

import (
	"go-base-api/app/helpers"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type GuestLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (input *GuestLoginRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		validation.Field(&input.Email, validation.Required.Error("Email is required"), validation.By(func(value interface{}) error {
			return helpers.ValidateOnlySpace(value)
		})),
		validation.Field(&input.Password, validation.Required.Error("Password is required"), validation.By(func(value interface{}) error {
			return helpers.ValidateOnlySpace(value)
		})),
	)
}
