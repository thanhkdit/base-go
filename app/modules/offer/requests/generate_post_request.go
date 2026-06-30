package requests

import (
	"go-base-api/app/helpers"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type GeneratePostRequest struct {
	Prompt string `json:"prompt"`
}

func (input *GeneratePostRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		validation.Field(&input.Prompt, validation.Required.Error("Prompt is required"), validation.By(func(value interface{}) error {
			return helpers.ValidateOnlySpace(value)
		})),
	)
}
