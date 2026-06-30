package auth_requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"go-base-api/app/helpers"
)

type RegisterZmaRequest struct {
	Email           string `validate:"email"`
	Phone           string `validate:"phone"`
	Name            string `json:"name"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"password_confirm"`
	ReferralBy      uint   `json:"referral_by"`
}

func (input *RegisterZmaRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		validation.Field(&input.Phone,
			validation.Required.Error("Phone is required"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
			validation.Length(1, 50).Error("Name must be at most 50 characters"),
		),
		validation.Field(&input.Name,
			validation.Required.Error("Name is required"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
			validation.Length(1, 50).Error("Name must be at most 50 characters"),
		),
		validation.Field(&input.Password,
			validation.Required.Error("Password is required"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
			validation.Length(6, 0).Error("Password must be at least 6 characters"),
		),
		validation.Field(&input.PasswordConfirm,
			validation.Required.Error("Password confirm is required"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
			validation.By(matchPassword(input.Password)),
		),
	)
}
