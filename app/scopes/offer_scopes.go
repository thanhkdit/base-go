package scopes

import (
	"go-base-api/app/configs"
	offerModel "go-base-api/app/modules/offer/models"
	"gorm.io/gorm"
)

func OfferActivePublicTingX() func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.
			Joins("JOIN offer_platforms ON offer_platforms.offer_id = offers.id").
			Where("offers.status = ?", offerModel.OfferStatusActive).
			Where("offers.visible_type = ?", offerModel.VisibleTypePublic).
			Where("offer_platforms.platform_id = ?", configs.PlatformTingX)
	}
}
