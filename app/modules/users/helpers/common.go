package helpers

import (
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func GetFirstNameLastName(name string) (string, string) {
	parts := strings.Split(name, " ")
	firstName := parts[0]
	lastName := strings.Join(parts[1:], " ")

	return firstName, lastName
}

func HashedPassword(password string) (string, error) {
	newPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	return string(newPassword), err
}

// CheckPasswordHash so sánh mật khẩu plain-text với mật khẩu đã được hash
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
