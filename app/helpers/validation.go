package helpers

import (
	"errors"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"regexp"
	"strings"
)

// FormatValidationErrors converts Ozzo validation errors into a map of field-specific error messages.
func FormatValidationErrors(err error) map[string]string {
	var errs validation.Errors
	if errors.As(err, &errs) {
		formatted := make(map[string]string)
		for field, e := range errs {
			formatted[field] = e.Error()
		}
		return formatted
	}
	return map[string]string{"error": err.Error()}
}
func RegexPasswordValidate() *regexp.Regexp {
	// Regex kiểm tra: ít nhất một chữ cái, một số, và một ký tự đặc biệt, với độ dài tối thiểu 8 ký tự
	return regexp.MustCompile(`^(?=.*[A-Za-z])(?=.*\d)(?=.*[!@#\$%\^&\*\(\)_\+\-=\[\]\{\};:\'",<>\./?\\|]).{8,}$`)
}

func ValidateOnlySpace(value interface{}) error {
	if str, ok := value.(string); ok {
		trimmed := strings.TrimSpace(str) // Loại bỏ khoảng trắng hai đầu
		if trimmed == "" {
			return errors.New("this field is required and cannot be empty or only spaces")
		}
	}
	return nil
}
