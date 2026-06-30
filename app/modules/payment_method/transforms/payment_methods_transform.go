package transforms

import (
	"github.com/gin-gonic/gin"
	"os"
)

func GetPaymentMethodsToMap(data any) gin.H {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		// Nếu không thể ép kiểu, trả về lỗi hoặc thông báo không hợp lệ
		return gin.H{
			"error": "Invalid data format",
		}
	}

	dataInfo, ok := dataMap["info"].(map[string]interface{})
	if !ok {
		// Nếu không thể ép kiểu, trả về lỗi hoặc thông báo không hợp lệ
		return gin.H{
			"error": "Invalid data format",
		}
	}

	// Kiểm tra sự tồn tại của trường "info" và ép kiểu sang `[]interface{}`
	dataAffiliatePaymentMethods, ok := dataInfo["affiliates-payments-methods"].([]interface{})
	if !ok {
		return gin.H{
			"error": "Invalid 'info' structure",
		}
	}
	// Tạo slice để lưu các rank sau khi xử lý
	var mapAffiliatePaymentMethods gin.H

	// Lặp qua từng phần tử trong infoField
	for _, item := range dataAffiliatePaymentMethods {
		// Ép kiểu từng phần tử sang map[string]interface{}
		itemAffiliatePaymentMethod, ok := item.(map[string]interface{})
		if !ok {
			continue // Bỏ qua phần tử không hợp lệ
		}

		currency := itemAffiliatePaymentMethod["currency"].(string)

		hotFixPaymentMethodThreshold := os.Getenv("PAYMENT_THRESHOLD")

		if currency == "VND" {
			// Thêm rank vào danh sách với các trường cần thiết
			mapAffiliatePaymentMethods = gin.H{
				"id":                                 itemAffiliatePaymentMethod["id"],
				"account_holder":                     itemAffiliatePaymentMethod["account_holder"],
				"account_number":                     itemAffiliatePaymentMethod["account_number"],
				"affiliate_id":                       itemAffiliatePaymentMethod["affiliate_id"],
				"bank":                               itemAffiliatePaymentMethod["bank"],
				"currency":                           itemAffiliatePaymentMethod["currency"],
				"payment_method_threshold_converted": hotFixPaymentMethodThreshold,
				//"payment_method_threshold_converted": itemAffiliatePaymentMethod["payment_method_threshold_converted"],
				//"payment_method":                     itemAffiliatePaymentMethod["payment_method"],
				//"approved_balance":                   itemAffiliatePaymentMethod["approved_balance"],
				//"bonus_balance":                      itemAffiliatePaymentMethod["bonus_balance"],
				//"branch":                             itemAffiliatePaymentMethod["branch"],
				//"currency":                           itemAffiliatePaymentMethod["currency"],
				//"payment_method_info":                itemAffiliatePaymentMethod["payment_method_info"],
				//"referral_balance":                   itemAffiliatePaymentMethod["referral_balance"],
			}
		}
	}

	// Trả về danh sách các rank
	return gin.H{
		"affiliates_payments_methods": mapAffiliatePaymentMethods,
	}
}
