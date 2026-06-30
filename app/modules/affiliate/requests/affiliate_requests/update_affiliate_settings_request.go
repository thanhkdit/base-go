package affiliate_requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type UpdateAffiliateSettingsRequest struct {
	NotifyEnabled        string `json:"notify_enabled,omitempty"`
	BiometricAuthEnabled string `json:"biometric_auth_enabled,omitempty"`
}

func (input *UpdateAffiliateSettingsRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		validation.Field(&input.NotifyEnabled,
			validation.In("0", "1").Error("this field must be 0 or 1"),
		),
		validation.Field(&input.BiometricAuthEnabled,
			validation.In("0", "1").Error("this field must be 0 or 1"),
		),
	)
}
