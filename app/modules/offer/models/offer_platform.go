package models

type OfferPlatform struct {
	ID         uint  `json:"id"`
	OfferID    uint  `gorm:"column:offer_id" json:"offer_id"`
	PlatformID uint8 `gorm:"column:platform" json:"platform_id"`
	CategoryID uint8 `gorm:"column:category" json:"category_id"`
}

func (OfferPlatform) TableName() string {
	return "offer_platforms"
}
