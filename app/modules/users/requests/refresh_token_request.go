package requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type RefreshToken struct {
	RefreshToken string `json:"refresh_token"`
}

func (input *RefreshToken) ValidateRequest() error {
	return validation.ValidateStruct(input,
		validation.Field(&input.RefreshToken,
			validation.Required.Error("Refresh token is required"),
		),
	)
}
