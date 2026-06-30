package auth_requests

import (
	"go-base-api/app/helpers"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

type RegisterRequest struct {
	Email           string `json:"email"`
	Name            string `json:"name"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"password_confirm"`
	ReferralBy      uint   `json:"referral_by"`
}

func (input *RegisterRequest) FieldReferralBy() uint {
	return input.ReferralBy
}

func (input *RegisterRequest) FieldAnswers() string {
	return ""
}

func (input *RegisterRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		validation.Field(&input.Email,
			validation.Required.Error("Email is required"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
			is.Email.Error("Invalid email format"),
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

// Helper function to match passwords
func matchPassword(password string) validation.RuleFunc {
	return func(value interface{}) error {
		if value != password {
			return validation.NewError("validation_password_confirm", "Passwords do not match")
		}
		return nil
	}
}
