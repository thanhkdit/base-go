package models

type OfferEcommerceSetting struct {
	ID              uint      `gorm:"primaryKey;unsigned" json:"id"`
	OfferID         uint      `gorm:"notNull;unique;unsigned" json:"offer_id"`
	IsActive        uint8     `gorm:"notNull;default:0" json:"is_active"` // 1 = active, 0 = inactive
	OriginLink      string    `gorm:"notNull;default:''" json:"origin_link"`
	EcommercePrefix string    `gorm:"notNull;default:''" json:"ecommerce_prefix"`
	EcommerceSuffix string    `gorm:"notNull;default:''" json:"ecommerce_suffix"`
	CreatedAt      int64     `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      int64     `gorm:"autoUpdateTime" json:"updated_at"`
}

func (OfferEcommerceSetting) TableName() string {
	return "offer_ecommerce_settings"
}
