package repositories

import (
	"go-base-api/app/modules/offer/models"

	"gorm.io/gorm"
)

type OfferImageRepository struct {
	DB *gorm.DB
}

func NewOfferImageRepository(db *gorm.DB) *OfferImageRepository {
	return &OfferImageRepository{DB: db}
}

func (r *OfferImageRepository) GetImagesByOfferID(offerID uint, imageType string) ([]models.OfferImage, error) {
	var images []models.OfferImage
	query := r.DB.Where("offer_id = ?", offerID)

	if imageType == "cashback" {
		query = query.Where("type = ?", "cashback")
	} else if imageType != "" {
		query = query.Where("type = ?", imageType)
	} else {
		query = query.Where("type != ? OR type IS NULL", "cashback")
	}

	err := query.Find(&images).Error
	if err != nil {
		return nil, err
	}
	return images, nil
}
