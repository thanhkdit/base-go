package transforms

import "github.com/gin-gonic/gin"

func GetBalancesToMap(data any) gin.H {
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
	infoBilling, ok := info["billing-affiliate-balance"].(map[string]interface{})
	if !ok {
		// Nếu không tìm thấy "data" hoặc kiểu không hợp lệ
		return gin.H{
			"error": "Invalid 'data' structure",
		}
	}

	return gin.H{
		"billing-affiliate-balance": gin.H{
			"amount_paid":               infoBilling["amount_paid"],
			"approved_balance":          infoBilling["approved_balance"],
			"available_advance":         infoBilling["available_advance"],
			"balance_due":               infoBilling["balance_due"],
			"balance_due_by_currencies": infoBilling["balance_due_by_currencies"],
			"bonus_balance":             infoBilling["bonus_balance"],
			"currency":                  infoBilling["currency"],
			"invoices_referral":         infoBilling["invoices_referral"],
			"pay_exclusive_offer":       infoBilling["pay_exclusive_offer"],
			"pending_balance":           infoBilling["pending_balance"],
			"referral_balance":          infoBilling["referral_balance"],
		},
	}
}
