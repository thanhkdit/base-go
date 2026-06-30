package helpers

import (
	"fmt"
	"time"
)

func CheckExpirationDate(startDate time.Time, endDate time.Time) bool {
	// Lấy múi giờ mặc định từ hệ thống (bạn có thể thay bằng múi giờ khác)
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh") // Thay đổi múi giờ nếu cần
	if err != nil {
		fmt.Println("Error loading time zone:", err)
		return false
	}

	// Lấy thời gian hiện tại với múi giờ đã chỉ định
	now := time.Now().In(loc)

	// So sánh ngày hiện tại với start_date và end_date
	if now.After(startDate) && now.Before(endDate) {
		return true
	}

	return false
}

func GetDayStr() string {
	now := time.Now()

	return now.Format("2006-01-02")
}
