package models

type OfferImage struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	OfferID  uint   `gorm:"column:offer_id" json:"offer_id"`
	ImageUrl string `gorm:"column:image_url" json:"image_url"`
	Type     string `gorm:"column:type" json:"type"`
}

func (OfferImage) TableName() string {
	return "offer_images"
}
