package affiliate_requests

import (
	"github.com/go-playground/validator/v10"
)

type UpdateFavoriteCategoriesRequest struct {
	CategoryItems string `json:"category_items" form:"category_items" validate:"required"`
}

func (r *UpdateFavoriteCategoriesRequest) ValidateRequest() error {
	validate := validator.New()
	return validate.Struct(r)
}
