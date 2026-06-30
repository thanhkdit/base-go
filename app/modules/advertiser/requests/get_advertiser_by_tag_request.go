package requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"go-base-api/app/helpers"
)

type GetAdvertisersByTagRequest struct {
	TagID string `form:"tag" json:"tag"`
}

func (request *GetAdvertisersByTagRequest) ValidateRequest() error {
	return validation.ValidateStruct(request,
		validation.Field(
			&request.TagID,
			validation.Required.Error("Tag id is require"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
		),
	)
}
