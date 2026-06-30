package transforms

import "github.com/gin-gonic/gin"

func GetRankToMap(data any) gin.H {
	dataMap, ok := data.(map[string]interface{})

	if !ok {
		// Nếu không thể ép kiểu, trả về lỗi hoặc thông báo không hợp lệ
		return gin.H{
			"error": "Invalid data format",
		}
	}

	// Kiểm tra sự tồn tại của trường "info" và ép kiểu sang `[]interface{}`
	infoField, ok := dataMap["info"].([]interface{})
	if !ok {
		return gin.H{
			"error": "Invalid 'info' structure",
		}
	}
	// Tạo slice để lưu các rank sau khi xử lý
	var ranks []gin.H

	// Lặp qua từng phần tử trong infoField
	for _, item := range infoField {
		// Ép kiểu từng phần tử sang map[string]interface{}
		rankData, ok := item.(map[string]interface{})
		if !ok {
			continue // Bỏ qua phần tử không hợp lệ
		}

		// Thêm rank vào danh sách với các trường cần thiết
		ranks = append(ranks, gin.H{
			"rank_id":          rankData["rank_id"],
			"rank_name":        rankData["rank_name"],
			"start_point_rank": rankData["start_point_rank"],
			"end_point_rank":   rankData["end_point_rank"],
			"image":            rankData["image"],
			"benefit":          rankData["benefit"],
		})
	}

	// Trả về danh sách các rank
	return gin.H{
		"ranks": ranks,
	}
}
