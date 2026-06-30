package requests

import (
	"github.com/go-playground/validator/v10"
)

type CreateDeepLinkRequest struct {
	OfferID     uint   `json:"offer_id" binding:"required"`
	AffiliateID uint   `json:"affiliate_id" binding:"required"`
	ProductLink string `json:"product_link"`
}

func (r *CreateDeepLinkRequest) ValidateRequest() error {
	validate := validator.New()
	return validate.Struct(r)
}
