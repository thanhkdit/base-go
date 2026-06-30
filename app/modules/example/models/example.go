package models

type Example struct {
	ID                 uint    `json:"id"`
	FirstName          string  `gorm:"column:firstname" json:"firstname"`
	LastName           string  `gorm:"column:lastname" json:"lastname"`
	Email              string  `json:"email"`
	Phone              string  `json:"phone"`
	ReferralType       uint16  `json:"referral_type"`
	ReferredBy         uint    `json:"referred_by"`
	ReferralCommission float64 `json:"referral_commission"`
	ReferralExp        uint    `json:"referral_exp"`
	AccessToken        string  `json:"access_token"`
	ExpirationTime     int64   `json:"expiration_time"`
	PasswordHash       string  `json:"password_hash"`
}

func (Example) TableName() string {
	return "example_table"
}
