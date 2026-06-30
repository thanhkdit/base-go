package models

import "time"

type UserOtp struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement"`
	Email      string    `gorm:"type:varchar(255);not null"`
	Otp        string    `gorm:"type:varchar(11);not null"`
	OtpExpired int64     `gorm:"type:bigint;not null"`
	CreatedAt  time.Time `gorm:"autoCreateTime"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime"`
}

func (UserOtp) TableName() string {
	return "user_otps"
}

const (
	OtpLength = 4
)
