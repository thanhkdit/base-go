package models

type AffiliateAppSetting struct {
	ID                   uint   `json:"id"`
	UserID               uint   `gorm:"column:user_id" json:"user_id"`
	NotifyEnabled        string `gorm:"column:notify_enabled" json:"notify_enabled"`
	BiometricAuthEnabled string `gorm:"column:biometric_auth_enabled" json:"biometric_auth_enabled"`
}

func (AffiliateAppSetting) TableName() string {
	return "affiliate_app_settings"
}
