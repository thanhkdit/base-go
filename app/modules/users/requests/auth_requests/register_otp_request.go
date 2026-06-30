package auth_requests

import (
	"go-base-api/app/helpers"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

type RegisterOtpRequest struct {
	Email           string `json:"email"`
	Phone           string `json:"phone"`
	Name            string `json:"name"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"password_confirm"`
	ReferralBy      uint   `json:"referral_by"`
	// Answers is a comma-separated list of answer_no, ordered by question_no (1-based).
	// Example: "1,2,3" => question_no 1 -> answer 1, question_no 2 -> answer 2, ...
	Answers string `json:"answer"`
	Otp     string `json:"otp"`
	Manager int    `json:"manager"` // Optional manager ID
}

func (input *RegisterOtpRequest) FieldReferralBy() uint {
	return input.ReferralBy
}

func (input *RegisterOtpRequest) FieldAnswers() string {
	return input.Answers
}

func (input *RegisterOtpRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		validation.Field(&input.Email,
			validation.Required.Error("Email is required"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
			is.Email.Error("Invalid email format"),
		),
		validation.Field(&input.Phone,
			validation.Required.Error("Phone is required"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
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
		validation.Field(&input.Answers,
			validation.Required.Error("Answers is required"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
		),
		validation.Field(&input.Otp,
			validation.Required.Error("Otp is required"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
		),
	)
}
