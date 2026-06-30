package models

type OfferGoal struct {
	ID          uint    `gorm:"primaryKey" json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Type        uint    `json:"type"`
	Revenue     uint    `json:"revenue"`
	Payout             float32 `json:"payout"`
	PayoutForAffiliate string  `json:"payout_for_affiliate"`
	IsDefault          uint    `json:"is_default"`
	Status      uint    `json:"status"`
	OfferID     uint    `json:"offer_id"`

	// Quan hệ n-1
	Offer Offer `gorm:"foreignKey:OfferID;references:ID" json:"offer"`
}

func (OfferGoal) TableName() string {
	return "offers_goals"
}

const (
	OfferGoalDefault = 1
)
