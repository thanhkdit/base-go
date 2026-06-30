package transforms

import (
	"github.com/gin-gonic/gin"
)

func GetOfferTransactionsToMap(data any) gin.H {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return gin.H{
			"error": "Invalid data format",
		}
	}

	dataBody, ok := dataMap["data"].(map[string]interface{})
	if !ok {
		return gin.H{
			"error": "Invalid 'data' structure",
		}
	}

	info, ok := dataBody["info"].(map[string]interface{})
	if !ok {
		return gin.H{
			"error": "Invalid 'data' structure",
		}
	}

	transactions, ok := info["transactions"].([]interface{})

	// Tạo slice để lưu các rank sau khi xử lý
	var mapTransactions []gin.H

	// Lặp qua từng phần tử trong infoField
	for _, item := range transactions {
		// Ép kiểu từng phần tử sang map[string]interface{}
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue // Bỏ qua phần tử không hợp lệ
		}

		var affIsPaid interface{} = 0
		if paidToAffiliate, ok := itemMap["paid_to_affiliate"].(map[string]interface{}); ok {
			if id, exists := paidToAffiliate["id"]; exists {
				affIsPaid = id
			}
		}

		// Thêm rank vào danh sách với các trường cần thiết
		mapTransactions = append(mapTransactions, gin.H{
			"added_timestamp": itemMap["added_timestamp"],
			"currency":        itemMap["currency"],
			"payout":          itemMap["payout"],
			"aff_is_paid":     affIsPaid,
		})
	}

	// Đang dùng: payout, added_timestamp
	return gin.H{
		"data": mapTransactions,
		"page": dataMap["page"],
	}
}
