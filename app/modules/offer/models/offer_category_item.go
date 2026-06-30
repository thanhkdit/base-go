package models

type OfferCategoryItem struct {
	ID             uint         `gorm:"primaryKey" json:"id"`
	OfferID        uint         `json:"offer_id"`
	CategoryItemID uint         `json:"category_item_id"`
	CategoryItem   CategoryItem `gorm:"foreignKey:CategoryItemID;references:ID" json:"category_item"`
}

func (OfferCategoryItem) TableName() string {
	return "offer_category_items"
}
