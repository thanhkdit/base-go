package models

import "go-base-api/core/database"

type Advertisers struct {
	ID             uint   `json:"id"`
	Email          string `json:"email" validate:"required,email,unique"`
	PasswordHash   string `json:"password_hash"`
	Role           string `json:"role"`
	AccessToken    string `json:"access_token"`
	ExpirationTime int64  `json:"expiration_time"`
}

func (Advertisers) TableName() string {
	return "users_advertisers"
}

func FindAdvertiserByEmail(email string) (*Advertisers, error) {
	var advertisers Advertisers

	if err := database.DB.Where("email = ?", email).First(&advertisers).Error; err != nil {
		return nil, err
	}

	return &advertisers, nil
}
