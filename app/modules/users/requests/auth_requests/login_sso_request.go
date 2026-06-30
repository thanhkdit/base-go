package auth_requests

import (
	"go-base-api/app/helpers"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type LoginSsoRequest struct {
	Token      string `json:"token"`
	Source     string `json:"source"`
	Phone      string `json:"phone"`
	ReferralBy uint   `json:"referral_by"`
	// Answers is a comma-separated list of answer_no, ordered by question_no (1-based).
	// Example: "1,2,3" => question_no 1 -> answer 1, question_no 2 -> answer 2, ...
	Answers string `json:"answer"`
}

func (input *LoginSsoRequest) FieldReferralBy() uint {
	return input.ReferralBy
}

func (input *LoginSsoRequest) FieldAnswers() string {
	return input.Answers
}

func (input *LoginSsoRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		validation.Field(&input.Token, validation.Required.Error("Token is required"), validation.By(func(value interface{}) error {
			return helpers.ValidateOnlySpace(value)
		})),
		validation.Field(&input.Source, validation.Required.Error("Source is required"), validation.By(func(value interface{}) error {
			return helpers.ValidateOnlySpace(value)
		})),
	)
}
