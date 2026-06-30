package models

type Setting struct {
	ID           uint   `json:"id" gorm:"primaryKey"`
	CategoryID   uint   `json:"category_id"`
	CategoryName string `json:"category_name"`
	ParamName    string `json:"param_name"`
	ParamValue   string `json:"param_value"`
	Sort         int    `json:"sort"`
	IsHidden     uint16 `json:"is_hidden"`
}

// TableName Table name.
func (Setting) TableName() string {
	return "settings"
}

var CategoryNames = map[string]string{
	"AffiliateGeneral": "AFFILIATE-GENERAL",
}

var ParamNames = map[string]string{
	"AffReferralProgram": "aff_referral_program",
}
