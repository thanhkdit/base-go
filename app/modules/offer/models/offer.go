package models

import (
	"go-base-api/app/configs"
	"go-base-api/app/modules/advertiser/models"
)

type Offer struct {
	ID               uint    `gorm:"primaryKey" json:"id"`
	Title            string  `json:"title"`
	Status           uint8   `json:"status"`
	VisibleType      string  `json:"visible_type"`
	Description      string  `json:"description"`
	InternalInfo     string  `json:"internal_info"`
	AdvertiserID     uint    `json:"advertiser_id"`
	Currency         string  `json:"currency"`
	Commission       string  `json:"commission"`
	Image            string  `json:"image"`
	Tags             string  `json:"tags"`
	DeepLinking      bool    `json:"deep_linking"`
	IsTax            bool    `json:"is_tax"`
	TaxPercent       float64 `json:"tax_percent"`
	Detail           string  `json:"detail"`
	CreateOrderApi   uint    `json:"create_order_api"`
	TrackingDomainID *uint   `json:"tracking_domain_id"`
	IsFeatured       uint    `json:"is_featured"`

	// Quan hệ 1-n
	OfferPlatforms []OfferPlatform `gorm:"foreignKey:OfferID;references:ID" json:"offer_platforms"`

	// Quan hệ n-1 (Offer thuộc về một Advertiser)
	Advertiser models.UserAdvertiser `gorm:"foreignKey:AdvertiserID;references:ID" json:"advertiser"`

	// Quan hệ 1-n (Goal)
	OfferGoals         []OfferGoal         `gorm:"foreignKey:OfferID;references:ID" json:"offer_goals"`
	OfferImages        []OfferImage        `gorm:"foreignKey:OfferID;references:ID" json:"offer_images"`
	OfferCategoryItems []OfferCategoryItem `gorm:"foreignKey:OfferID;references:ID" json:"offer_category_items"`

	CategoryID configs.OfferCategory `json:"category_id"`
}

func (Offer) TableName() string {
	return "offers"
}

const (
	OfferStatusActive = 1
)

const (
	VisibleTypePublic = 1
)
