package models

import (
	"go-base-api/app/modules/users/models"
	"time"
)

type SettingReferral struct {
	ID                        uint      `json:"id" gorm:"primaryKey"`
	AffiliateID               uint      `json:"affiliate_id"`
	Type                      string    `json:"type" gorm:"type:varchar(50);not null"`
	AffReferralProgram        uint16    `json:"aff_referral_program"`
	AffReferralCommissionType uint16    `json:"aff_referral_commission_type"`
	AffReferralCommission     float64   `json:"aff_referral_commission"`
	AffReferralCommissionExp  uint      `json:"aff_referral_commission_exp"`
	StartDate                 time.Time `json:"start_date" gorm:"type:date"`
	EndDate                   time.Time `json:"end_date" gorm:"type:date"`
	Created                   uint64    `json:"created"` // Unix timestamp
	Updated                   uint64    `json:"updated"` // Unix timestamp

	Affiliates models.Affiliates `json:"user" gorm:"foreignKey:AffiliateID;references:ID"`
}

// TableName Table name.
func (SettingReferral) TableName() string {
	return "setting_referrals"
}

var ReferralType = map[uint16]string{
	1: "percentage",
	2: "flat",
}
