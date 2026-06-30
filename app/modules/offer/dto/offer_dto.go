package dto

type OutputTagAndCategories struct {
	CategoryID uint8         `json:"category_id"`
	Tags       []TagResponse `json:"tags"`
}

type TagResponse struct {
	ID      uint   `json:"id"`
	TitleVN string `json:"title_vn"`
}

type CategoryTags struct {
	CategoryID uint8  `json:"category_id"`
	Tags       string `json:"tags"`
}

type TagWithImage struct {
	ID      uint   `json:"id"`
	Title   string `json:"title"`
	TitleVn string `json:"title_vn"`
	Image   string `json:"image"` // Đảm bảo là string
}

type GeneratePostResponse struct {
	Content        string `json:"content"`
	OfferRemaining int    `json:"offer_remaining"`
	DailyRemaining int    `json:"daily_remaining"`
}
