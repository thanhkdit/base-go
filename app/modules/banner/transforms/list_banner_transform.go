package transforms

import (
	"go-base-api/app/modules/banner/models"
)

// BannerResponse định nghĩa cấu trúc response cho banner
type BannerResponse struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	Thumb    string `json:"thumb"`
	Link     string `json:"link"`
	Category string `json:"category"`
	Type     string `json:"type"`
	Detail   string `json:"detail"`
	Date     string `json:"date"`
}

// TransformBanner chuyển đổi từ Banner model sang BannerResponse
func TransformBanner(banner models.Banner) BannerResponse {
	return BannerResponse{
		ID:       banner.ID,
		Title:    banner.Title,
		Thumb:    banner.Thumb,
		Link:     banner.Link,
		Category: banner.Category,
		Type:     banner.Type,
		Detail:   banner.Detail,
		Date:     banner.Date,
	}
}

// GetBannersToMap chuyển đổi slice của Banner models
func GetBannersToMap(banners []models.Banner) []BannerResponse {
	result := make([]BannerResponse, len(banners))
	for i, banner := range banners {
		result[i] = TransformBanner(banner)
	}
	return result
}
