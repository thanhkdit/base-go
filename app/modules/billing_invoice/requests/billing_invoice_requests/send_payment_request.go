package billing_invoice_requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type SendPaymentRequest struct {
	AffiliateID   uint   `json:"affiliate_id"`
	Currency      string `json:"currency"`
	NotInOfferIDs []int  `json:"not_in_offer_ids"`
}

func (request *SendPaymentRequest) ValidateRequest() error {
	return validation.ValidateStruct(request)
}

// SetDefaultValues Set default values
func (request *SendPaymentRequest) SetDefaultValues() {
	if request.Currency == "" {
		request.Currency = "VND"
	}
	if len(request.NotInOfferIDs) == 0 {
		request.NotInOfferIDs = []int{}
	}
}
