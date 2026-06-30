package affiliate_requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// UpdateIsCompletedTutorialRequest là cấu trúc dữ liệu để nhận yêu cầu cập nhật thẻ căn cước.
type UpdateIsCompletedTutorialRequest struct {
	IsCompletedTutorial uint8 `form:"is_completed_tutorial"`
}

// ValidateRequest sử dụng Ozzo Validation để xác thực yêu cầu
func (input *UpdateIsCompletedTutorialRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		// Xác thực các trường dữ liệu
		validation.Field(&input.IsCompletedTutorial, validation.Required, validation.In(uint8(1), uint8(0))),
	)
}
