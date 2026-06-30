package models

import (
	"go-base-api/app/modules/affiliate/models"
	"go-base-api/core/database"
)

type Affiliates struct {
	ID             uint   `json:"id"`
	Image          string `json:"image"`
	Firstname      string `json:"firstname"`
	CompanyName    string `json:"company_name"`
	Email          string `json:"email" validate:"required,email,unique"`
	PasswordHash   string `json:"password_hash"`
	Role           string `json:"role"`
	AccessToken    string `json:"access_token"`
	ExpirationTime int64  `json:"expiration_time"`
}

func (Affiliates) TableName() string {
	return "users_affiliates"
}

func FindAffiliateByEmail(email string) (*Affiliates, error) {
	var affiliates Affiliates

	if err := database.DB.Where("email = ?", email).Where("status NOT IN ?", []int{models.AffiliateStatusDelete, models.AffiliateStatusAdminDelete}).First(&affiliates).Error; err != nil {
		return nil, err
	}

	return &affiliates, nil
}

const (
	UserTypeF0 = 0
	UserTypeF1 = 1
	UserTypeF2 = 2
	UserTypeF3 = 3
)
