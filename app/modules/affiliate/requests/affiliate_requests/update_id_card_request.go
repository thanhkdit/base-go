package affiliate_requests

import (
	"errors"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"go-base-api/app/helpers"
	"mime/multipart"
)

// UpdateIDCardRequest là cấu trúc dữ liệu để nhận yêu cầu cập nhật thẻ căn cước.
type UpdateIDCardRequest struct {
	BirthDay             string                `form:"birth_day"`
	IssueDate            string                `form:"issue_date"`
	PlaceOfIssue         string                `form:"place_of_issue"`
	ImageBackIDCard      *multipart.FileHeader `form:"image_back_id_card"`
	ImageFrontIDCard     *multipart.FileHeader `form:"image_front_id_card"`
	IdentificationNumber string                `form:"identification_number"`
}

// ValidateRequest sử dụng Ozzo Validation để xác thực yêu cầu
func (input *UpdateIDCardRequest) ValidateRequest() error {
	return validation.ValidateStruct(input,
		// Xác thực các trường dữ liệu
		validation.Field(&input.BirthDay, validation.Required, validation.Date("2006-01-02")),
		validation.Field(&input.IssueDate, validation.Required, validation.Date("2006-01-02")),
		validation.Field(&input.PlaceOfIssue, validation.Required, validation.By(func(value interface{}) error {
			return helpers.ValidateOnlySpace(value)
		})),
		validation.Field(&input.IdentificationNumber, validation.Required, validation.By(func(value interface{}) error {
			return helpers.ValidateOnlySpace(value)
		})),

        validation.Field(&input.ImageFrontIDCard, validation.By(func(value interface{}) error {
            if value == nil {
                return nil
            }

            if file, ok := value.(*multipart.FileHeader); ok {
                if file == nil {
                    return nil
                }

                if !isImage(file.Filename) {
                    return errors.New("front image must be an image file")
                }
                if file.Size > 50*1024*1024 {
                    return errors.New("front image size exceeds the limit of 50MB")
                }
            }
            return nil
        })),

        validation.Field(&input.ImageBackIDCard, validation.By(func(value interface{}) error {
            if value == nil {
                return nil
            }
            if file, ok := value.(*multipart.FileHeader); ok {
                if file == nil {
                    return nil
                }

                if !isImage(file.Filename) {
                    return errors.New("back image must be an image file")
                }
                if file.Size > 50*1024*1024 {
                    return errors.New("back image size exceeds the limit of 50MB")
                }
            }
            return nil
        })),
	)
}

// isImage kiểm tra xem tệp có phải là ảnh không (dựa trên đuôi tệp)
func isImage(filename string) bool {
	// Danh sách các đuôi tệp ảnh hợp lệ
	allowedExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tiff"}
	for _, ext := range allowedExtensions {
		if len(filename) > len(ext) && filename[len(filename)-len(ext):] == ext {
			return true
		}
	}
	return false
}
