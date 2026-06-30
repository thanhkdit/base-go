package models

type BillingAffiliatesPaymentsMethods struct {
	ID                uint   `gorm:"primaryKey" json:"id"`
	AffiliateID       uint   `gorm:"column:affiliate_id" json:"affiliate_id"`
	PaymentMethodID   uint   `gorm:"column:payment_method_id" json:"payment_method_id"`
	PaymentMethodInfo string `gorm:"column:payment_method_info" json:"payment_method_info"`
	AccountHolder     string `gorm:"column:account_holder" json:"account_holder"`
	AccountNumber     string `gorm:"column:account_number" json:"account_number"`
	Bank              string `gorm:"column:bank" json:"bank"`
	Branch            string `gorm:"column:branch" json:"branch"`
	Status            uint8  `gorm:"column:status" json:"status"`
	Currency          string `gorm:"column:currency" json:"currency"`
	Created           int64  `gorm:"column:created" json:"created"`
	Updated           int64  `gorm:"column:updated" json:"updated"`
}

// TableName chỉ định tên bảng trong cơ sở dữ liệu
func (BillingAffiliatesPaymentsMethods) TableName() string {
	return "billing_affiliates_payments_methods"
}
