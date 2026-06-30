package auth_requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/users/models"
)

type GenOTPResetPasswordInput struct {
	Email string `json:"email"`
}
type ValidOTPResetPasswordInput struct {
	Email string `json:"email"`
	Otp   string `json:"otp"`
}
type ResetPasswordInput struct {
	Email    string `json:"email"`
	Token    string `json:"token"`
	Password string `json:"password"`
}

func (r *GenOTPResetPasswordInput) ValidateGenOTPResetPasswordInput() error {
	return validation.ValidateStruct(r,
		validation.Field(&r.Email,
			validation.Required.Error("Email is require"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
			is.Email.Error("Invalid email format")))
}

func (r *ValidOTPResetPasswordInput) ValidateValidResetPasswordRequest() error {
	return validation.ValidateStruct(r,
		validation.Field(&r.Email,
			validation.Required.Error("Email is require"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
			is.Email.Error("Invalid email format")),
		validation.Field(&r.Otp,
			validation.Required.Error("Otp is require"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
			validation.Length(models.OtpLength, models.OtpLength).Error("Invalid otp"),
		),
	)
}

func (r *ResetPasswordInput) ValidateResetPasswordRequest() error {
	return validation.ValidateStruct(r,
		validation.Field(&r.Token,
			validation.Required.Error("Token is require"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
		),
		validation.Field(&r.Password,
			validation.Required.Error("Password is require"),
			validation.By(func(value interface{}) error {
				return helpers.ValidateOnlySpace(value)
			}),
			validation.Length(6, 0).Error("Password must be at least 6 characters long"), // Kiểm tra độ dài
		),
	)
}
