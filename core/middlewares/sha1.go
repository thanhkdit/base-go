package middlewares

import (
	"encoding/base64"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/affiliate/models"
	authModel "go-base-api/core/authentication/models"
	"go-base-api/global"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func SHA1AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("X-Auth-Token") // Lấy token từ header
		if tokenString == "" {
			helpers.ResponseError(c, http.StatusUnauthorized, "Missing token")
			c.Abort()

			return
		}

		// Giải mã token và xác minh với secretKey
		isValid, user := validateTokenWithSHA1(tokenString)
		if !isValid {
			helpers.ResponseError(c, http.StatusUnauthorized, "Invalid token")
			c.Abort()

			return
		}

		// Giả sử token chứa thông tin user_id và role sau khi được mã hóa SHA-1
		// Thông tin này có thể được lưu trữ ở đâu đó (DB hoặc Redis) để kiểm tra khi cần
		_, exists := c.Get("user")
		if !exists {
			c.Set("user", user)
			c.Set("token", tokenString) // Gộp luôn token nếu cần
		}

		c.Next()
	}
}

func validateTokenWithSHA1(token string) (bool, *models.UsersAffiliates) {
	// Giải mã token từ Base64
	decodedTokenBytes, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		return false, nil // Token không hợp lệ nếu giải mã thất bại
	}
	decodedToken := string(decodedTokenBytes)

	// Truy vấn danh sách user từ cơ sở dữ liệu để so sánh
	var user *models.UsersAffiliates
	result := global.DB.
		Select("id, firstname, lastname, email, phone, image_back_id_card, image_front_id_card, birth_day, issue_date, place_of_issue, identification_number, expiration_time, is_completed_tutorial, favorite_categories").
		Where("access_token = ?", decodedToken).First(&user)

	if result.Error != nil {
		return false, nil // Không tìm thấy user tương ứng với token
	}
	// Dữ liệu cần để xác thực token
	expirationTime := user.ExpirationTime

	// Kiểm tra thời gian hết hạn
	currentTime := time.Now().Unix()
	if currentTime-expirationTime >= 0 { // Token hết hạn
		return false, nil
	}

	// Cập nhật expiration_time thành now + 24h
	newExpirationTime := currentTime + authModel.SessionLifeTime
	updateResult := global.DB.Model(&user).Update("expiration_time", newExpirationTime)
	if updateResult.Error != nil {
		return false, nil // Cập nhật thất bại
	}

	// Trả về thông tin user_id và role nếu token hợp lệ
	return true, user
}
