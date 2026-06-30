package models

type OfferPromptSetting struct {
	ID              uint   `json:"id"`
	OfferID         uint   `gorm:"column:offer_id" json:"offer_id"`
	Prompt          string `gorm:"column:prompt" json:"prompt"`
	ContentSettings string `gorm:"column:content_settings" json:"content_settings"`
}

func (OfferPromptSetting) TableName() string {
	return "offer_prompt_settings"
}
