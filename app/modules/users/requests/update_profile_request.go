package requests

import (
	"encoding/base64"
	"errors"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"strings"
)

// UpdateProfileRequest represents the payload for updating user profiles.
type UpdateProfileRequest struct {
	Name       string `form:"name,omitempty" json:"name,omitempty"`
	Phone      string `form:"phone,omitempty" json:"phone,omitempty"`
	Address    string `form:"address,omitempty" json:"address,omitempty"`
	City       string `form:"city,omitempty" json:"city,omitempty"`
	PostalCode string `form:"postal_code,omitempty" json:"postal_code,omitempty"` // Precinct / Commune
	Region     string `form:"region,omitempty" json:"region,omitempty"`           // District
	ImageData  string `form:"image_data,omitempty" json:"image_data,omitempty"`   // District
}

// validateImageSize kiểm tra kích thước ảnh có vượt quá 10MB hay không.
func validateImageSize(value interface{}) error {
	if imageData, ok := value.(string); ok && imageData != "" {
		// Loại bỏ tiền tố "data:image/png;base64,"
		if strings.Contains(imageData, ", ") {
			parts := strings.Split(imageData, ", ")
			if len(parts) > 1 {
				imageData = parts[1]
			}
		}

		decoded, err := base64.StdEncoding.DecodeString(imageData)
		if err != nil {
			return errors.New("image data is not base64 encoded")
		}

		const maxSize = 50 * 1024 * 1024
		if len(decoded) > maxSize {
			return errors.New("image's size exceeds the limit of 50MB")
		}
	}
	return nil
}

// ValidateRequest validates the UpdateProfileRequest struct.
func (input *UpdateProfileRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		validation.Field(&input.ImageData, validation.By(validateImageSize)),
	)
}
