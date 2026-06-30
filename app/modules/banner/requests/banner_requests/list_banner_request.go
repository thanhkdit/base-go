package banner_requests

import (
	"go-base-api/app/configs"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type ListBannerRequest struct {
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
	Type     string `form:"type" operator:"="`        // exact match
	Category string `form:"category" operator:"LIKE"` // partial match
}

func (r *ListBannerRequest) SetDefaultValues() {
	if r.Page == 0 {
		r.Page = 1
	}
	if r.PageSize == 0 {
		r.PageSize = configs.PageSize1
	}
}

func (input *ListBannerRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		validation.Field(&input.Page,
			validation.Required.Error("page is required"),
			validation.Min(1).Error("page must be greater than or equal to 1"),
		),
		validation.Field(&input.PageSize,
			validation.Required.Error("page_size is required"),
			validation.Min(1).Error("page_size must be greater than or equal to 1"),
		),
	)
}
