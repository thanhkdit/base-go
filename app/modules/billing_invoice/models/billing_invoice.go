package models

type BillingInvoice struct {
	ID                 uint    `json:"id"`
	FirstName          string  `gorm:"column:firstname" json:"firstname"`
	LastName           string  `gorm:"column:lastname" json:"lastname"`
	Email              string  `json:"email"`
	ReferralType       uint16  `json:"referral_type"`
	ReferredBy         uint    `json:"referred_by"`
	ReferralCommission float64 `json:"referral_commission"`
	ReferralExp        uint    `json:"referral_exp"`
	AccessToken        string  `json:"access_token"`
	ExpirationTime     int64   `json:"expiration_time"`
}

func (BillingInvoice) TableName() string {
	return "billing_invoices"
}
