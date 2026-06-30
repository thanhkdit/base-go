package affiliate_requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type DeleteAccountRequest struct {
	Status int `json:"status,omitempty"`
}

func (request *DeleteAccountRequest) ValidateRequest() error {
	return validation.ValidateStruct(request)
}
