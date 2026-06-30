package transforms

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/configs"
	"go-base-api/app/modules/offer/models"
)

func GetTagsInCategoryInsuranceTransform(data []models.Tag) gin.H {
	var result []gin.H
	tags := configs.TagInsurances // [8]string{"Oto", "Xe máy", "Sức khỏe", "Trẻ em", "Điện máy", "Nhà ở", "Tai nạn", "Du lịch"}

	// Tạo map để tra cứu nhanh các title_vn đã có trong data
	existingTags := make(map[string]models.Tag)
	for _, item := range data {
		existingTags[item.TitleVn] = item
	}

	// Duyệt qua tất cả các tags cần có
	for _, tag := range tags {
		// Kiểm tra xem tag đã có trong data hay chưa
		if item, exists := existingTags[tag]; exists {
			// Đã tồn tại trong data
			result = append(result, gin.H{
				"id":       item.ID,
				"title":    item.Title,
				"title_vn": item.TitleVn,
			})
		} else {
			// Chưa tồn tại trong data, thêm item rỗng
			result = append(result, gin.H{
				"id":       0,
				"title":    tag,
				"title_vn": tag,
			})
		}
	}

	return gin.H{
		"tags": result,
	}
}
