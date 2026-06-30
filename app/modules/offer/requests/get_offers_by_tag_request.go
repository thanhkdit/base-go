package requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type GetOffersByTagRequest struct {
	TagID        string `form:"tag,omitempty" json:"tag,omitempty"`
	Group        string `form:"group,omitempty" json:"group,omitempty"`
	AdvertiserID string `form:"advertiser_id,omitempty" json:"advertiser_id,omitempty"`
	Title        string `form:"title,omitempty" json:"title,omitempty"`
	IsFeatured   *int   `form:"is_featured,omitempty" json:"is_featured,omitempty"`
}

func (request *GetOffersByTagRequest) ValidateRequest() error {
	return validation.ValidateStruct(request,
		validation.Field(
			&request.TagID,
			validation.Required.Error("Tag id is require"),
		),
	)
}
