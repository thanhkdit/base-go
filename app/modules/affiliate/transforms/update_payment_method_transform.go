package transforms

import (
	"github.com/gin-gonic/gin"
)

// UpdatePaymentMethodToMap Transform data to map.
func UpdatePaymentMethodToMap(data any) gin.H {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		// Nếu không thể ép kiểu, trả về lỗi hoặc thông báo không hợp lệ
		return gin.H{
			"error": "Invalid data format",
		}
	}

	// Truy cập vào các thuộc tính con của data
	info, ok := dataMap["info"].(map[string]interface{})
	if !ok {
		// Nếu không tìm thấy "data" hoặc kiểu không hợp lệ
		return gin.H{
			"error": "Invalid 'data' structure",
		}
	}

	// Truy cập vào các thuộc tính con của data
	paymentMethod, ok := info["paymentMethod"].(map[string]interface{})
	if !ok {
		// Nếu không tìm thấy "data" hoặc kiểu không hợp lệ
		return gin.H{
			"error": "Invalid 'data' structure",
		}
	}

	return gin.H{
		"payment_method": gin.H{
			"id":             paymentMethod["id"],
			"account_holder": paymentMethod["account_holder"],
			"account_number": paymentMethod["account_number"],
			"bank":           paymentMethod["bank"],
			//"branch":              paymentMethod["branch"],
			//"currency":            paymentMethod["currency"],
			//"payment_commission":  paymentMethod["payment_commission"],
			//"payment_method_id":   paymentMethod["payment_method_id"],
			//"payment_method_info": paymentMethod["payment_method_info"],
			//"payment_method_logo": paymentMethod["payment_method_logo"],
			//"payment_threshold":   paymentMethod["payment_threshold"],
			//"title":               paymentMethod["title"],
		},
	}
}
