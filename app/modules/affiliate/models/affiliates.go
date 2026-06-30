package models

import (
	"go-base-api/core/database"
	"time"
)

type UsersAffiliates struct {
	ID                   uint      `json:"id"`
	FirstName            string    `gorm:"column:firstname" json:"firstname"`
	LastName             string    `gorm:"column:lastname" json:"lastname"`
	CompanyName          string    `gorm:"column:company_name" json:"company_name"`
	Address              string    `gorm:"column:address" json:"address"`
	City                 string    `gorm:"column:city" json:"city"`
	Country              string    `gorm:"column:country" json:"country"`
	PostalCode           string    `gorm:"column:postal_code" json:"postal_code"`
	Region               string    `gorm:"column:region" json:"region"`
	Email                string    `json:"email"`
	Phone                string    `json:"phone"`
	ReferralType         uint16    `json:"referral_type"`
	ReferredBy           uint      `json:"referred_by"`
	ReferralCommission   float64   `json:"referral_commission"`
	ReferralExp          uint      `json:"referral_exp"`
	AccessToken          string    `json:"access_token"`
	AuthKey              string    `json:"auth_key"`
	ExpirationTime       int64     `json:"expiration_time"`
	UserType             uint8     `json:"user_type" gorm:"column:user_type"`
	PasswordHash         string    `json:"password_hash"`
	Image                string    `json:"image"`
	ImageBackIDCard      string    `json:"image_back_id_card"`
	ImageFrontIDCard     string    `json:"image_front_id_card"`
	BirthDay             time.Time `json:"birth_day"`
	IssueDate            time.Time `json:"issue_date"`
	PlaceOfIssue         string    `json:"place_of_issue"`
	IdentificationNumber string    `json:"identification_number"`
	Status               uint8     `json:"status"`
	Timezone             string    `json:"timezone"`
	FromPlatformId       uint      `json:"from_platform_id"`
	Created              int64     `json:"created"`
	Updated              int64     `json:"updated"`
	IP                   string    `json:"ip" gorm:"type:varchar(50)"`
	IsCompletedTutorial  uint8     `json:"is_completed_tutorial"`
	FavoriteCategories   string    `json:"favorite_categories"`
}

func (UsersAffiliates) TableName() string {
	return "users_affiliates"
}

func (UsersAffiliates) FindAffiliateByEmail(email string) (*UsersAffiliates, error) {
	affiliates := &UsersAffiliates{}

	if err := database.DB.Where("email = ?", email).Where("status NOT IN ?", []int{AffiliateStatusDelete, AffiliateStatusAdminDelete}).First(affiliates).Error; err != nil {
		return nil, err
	}

	return affiliates, nil
}

const (
	AffiliateStatusActive      = 1
	AffiliateStatusAdminDelete = 5
	AffiliateStatusDelete      = 3
	IsCompletedTutorialYes     = 1
	IsCompletedTutorialNo      = 0
)
