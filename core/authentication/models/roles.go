package models

import (
	"errors"
	"fmt"
	"go-base-api/app/modules/affiliate/models"
	"go-base-api/core/database"
	"gorm.io/gorm"
	"time"
)

type Roles struct {
	UserId           uint   `json:"user_id"`
	Email            string `json:"email"`
	AccessToken      string `json:"access_token"`
	Role             string `json:"role"`
	TemporaryToken   string `json:"temporary_token"`
	RefreshToken     string `json:"refresh_token"`
	RefreshExpiresAt int64  `json:"refresh_expires_at"`
}

func (Roles) TableName() string { return "users_roles" }

func GetRoleByEmail(email string) (string, error) {
	var role Roles

	err := database.DB.Where("email = ?", email).First(&role).Error
	if err != nil {
		fmt.Printf("Error fetching role for email %s: %v\n", email, err)

		return "", err
	}
	return role.Role, nil
}

func CheckRefreshTokenValid(refreshToken string) (bool, *Roles, error) {
	var role Roles

	err := database.DB.
		Where("refresh_token = ?", refreshToken).
		First(&role).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil, nil
		}
		return false, nil, err
	}

	if time.Now().Unix() > role.RefreshExpiresAt {
		return false, nil, nil
	}

	return true, &role, nil
}

func UpdateToken(oldToken string, newToken string) error {
	var role Roles

	// Get role
	err := database.DB.Where("access_token = ?", oldToken).First(&role).Error
	if err != nil {
		return err
	}

	// Update token in roles table.
	role.AccessToken = newToken
	err = database.DB.Model(&role).Where("access_token = ?", oldToken).Updates(Roles{AccessToken: newToken}).Error
	if err != nil {
		return err
	}

	// Update token in users_affiliates table.
	err = database.DB.Model(&models.UsersAffiliates{}).Where("access_token = ?", oldToken).
		Update("access_token", newToken).Error
	if err != nil {
		return err
	}

	return nil
}

func GetRoleByAccessToken(accessToken string) (Roles, error) {
	var role Roles

	err := database.DB.Where("access_token = ?", accessToken).First(&role).Error
	if err != nil {
		fmt.Printf("Error fetching role for access token: %+v", err)
		return Roles{}, err
	}

	return role, nil
}

func CreateRoleAffiliate(affiliate *models.UsersAffiliates) error {
	err := database.DB.Create(&Roles{
		UserId:      affiliate.ID,
		Email:       affiliate.Email,
		AccessToken: affiliate.AccessToken,
		Role:        BaseAffiliate,
	}).Error

	if err != nil {
		fmt.Printf("Error creating role affiliate for email %s: %v\n", affiliate.Email, err)

		return err
	}

	return nil
}
