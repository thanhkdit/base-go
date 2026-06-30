package payment_method

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"go-base-api/app/configs"
	"go-base-api/app/helpers"
)

type UpdatePaymentMethodRequest struct {
	AccountHolder     string `json:"account_holder"`
	AccountNumber     string `json:"account_number"`
	AffiliateID       uint   `json:"affiliate_id"`
	Bank              string `json:"bank"`
	Currency          string `json:"currency"`
	EventAction       string `json:"event_action"`
	PaymentMethodID   uint8  `json:"payment_method_id"`
	PaymentMethodInfo string `json:"payment_method_info"`
}

func (input *UpdatePaymentMethodRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		validation.Field(&input.AccountHolder, validation.Required.Error("Account holder is required"), validation.By(func(value interface{}) error {
			return helpers.ValidateOnlySpace(value)
		})),
		validation.Field(&input.AccountNumber, validation.Required.Error("Account number is required"), validation.By(func(value interface{}) error {
			return helpers.ValidateOnlySpace(value)
		})),
		validation.Field(&input.AffiliateID, validation.Required.Error("Affiliate id is required"), validation.By(func(value interface{}) error {
			return helpers.ValidateOnlySpace(value)
		})),
		validation.Field(&input.Bank, validation.Required.Error("Bank is required"), validation.By(func(value interface{}) error {
			return helpers.ValidateOnlySpace(value)
		})),
		validation.Field(&input.PaymentMethodInfo, validation.Required.Error("Payment method info is required"), validation.By(func(value interface{}) error {
			return helpers.ValidateOnlySpace(value)
		})),
	)
}

// SetDefaultValues Set default values
func (input *UpdatePaymentMethodRequest) SetDefaultValues() {
	input.EventAction = "update"
	input.Currency = "VND"
	input.PaymentMethodID = configs.WireTransfer // Default for VND.
}
