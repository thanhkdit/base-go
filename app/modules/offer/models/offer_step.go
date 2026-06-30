package models

type OfferStep struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	OfferID     uint   `json:"offer_id"`
	Step        uint   `json:"step"`
	Description string `json:"description"`
	VideoSrc    string `json:"video_src"`
}

func (OfferStep) TableName() string {
	return "offer_steps"
}
