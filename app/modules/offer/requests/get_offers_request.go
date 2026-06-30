package requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type GetOffersRequest struct {
	CategoryID uint8  `form:"category_id"`
	IsFeatured *int   `form:"is_featured"`
	Search     string `form:"search"`
	GroupID    uint   `form:"group_id"`
	IsCashback *int   `form:"is_cashback"`
}

func (request *GetOffersRequest) ValidateRequest() error {
	return validation.ValidateStruct(request)
}
