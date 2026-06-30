package transforms

import (
	"github.com/gin-gonic/gin"
)

func GetRankUserToMap(data any) gin.H {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		// Nếu không thể ép kiểu, trả về lỗi hoặc thông báo không hợp lệ
		return gin.H{
			"error": "Invalid data format",
		}
	}

	// Truy cập vào các thuộc tính con của data
	info, ok := dataMap["info"].([]interface{})
	if !ok {
		// Nếu không tìm thấy "data" hoặc kiểu không hợp lệ
		return gin.H{
			"error": "Invalid 'data' structure",
		}
	}

	// Tạo slice để lưu các rank sau khi xử lý
	var mapRankUsers []gin.H

	// Lặp qua từng phần tử trong infoField
	for _, item := range info {
		// Ép kiểu từng phần tử sang map[string]interface{}
		itemAffiliatePaymentMethod, ok := item.(map[string]interface{})
		if !ok {
			continue // Bỏ qua phần tử không hợp lệ
		}

		// Thêm rank vào danh sách với các trường cần thiết
		mapRankUsers = append(mapRankUsers, gin.H{
			"id":               itemAffiliatePaymentMethod["id"],
			"rank_id":          itemAffiliatePaymentMethod["rank_id"],
			"rank_name":        itemAffiliatePaymentMethod["rank_name"],
			"tingx_point":      itemAffiliatePaymentMethod["tingx_point"],
			"tingx_point_rank": itemAffiliatePaymentMethod["tingx_point_rank"],
			"firstname":        itemAffiliatePaymentMethod["firstname"],
			"image":            itemAffiliatePaymentMethod["image"],
			"lastname":         itemAffiliatePaymentMethod["lastname"],
			"position":         itemAffiliatePaymentMethod["position"],
		})
	}

	return gin.H{
		"ranks": mapRankUsers,
	}
}
