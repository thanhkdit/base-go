package auth_requests

import (
    validation "github.com/go-ozzo/ozzo-validation/v4"
    "go-base-api/app/helpers"
)

type LoginZmaRequest struct {
    Phone     string `json:"phone"`
    Name      string `json:"name"`
    Email     string `json:"email"`
    ID        int    `json:"id"`
    Signature string `json:"signature"`
    Timestamp string `json:"timestamp"`
}

func (input *LoginZmaRequest) ValidateRequest() error {
    return validation.ValidateStruct(input,
        validation.Field(&input.Phone,
            validation.Required.Error("Phone is required"),
            validation.By(func(value interface{}) error {
                return helpers.ValidateOnlySpace(value)
            }),
            validation.Length(1, 255).Error("Phone must be at most 255 characters"),
        ),
        validation.Field(&input.Name,
            validation.Required.Error("Name is required"),
            validation.By(func(value interface{}) error {
                return helpers.ValidateOnlySpace(value)
            }),
            validation.Length(1, 255).Error("Phone must be at most 255 characters"),
        ),
    )
}
