package repositories

import (
	"go-base-api/app/modules/advertiser/models"
	"go-base-api/app/scopes"
	"go-base-api/app/shared/repositories"

	"gorm.io/gorm"
)

type AdvertiserRepository struct {
	*repositories.BaseRepository[models.UserAdvertiser]
}

func NewAdvertiserRepository(db *gorm.DB) *AdvertiserRepository {
	return &AdvertiserRepository{
		BaseRepository: repositories.NewBaseRepository[models.UserAdvertiser](db),
	}
}

func (r *AdvertiserRepository) GetAdvertisersByTag(tagID string) ([]models.UserAdvertiser, error) {
	var advertisers []models.UserAdvertiser

	// Thực hiện JOIN giữa advertisers và offers
	err := r.DB.
		Joins("JOIN offers ON offers.advertiser_id = users_advertisers.id").
		Where("FIND_IN_SET(?, offers.tags)", tagID).
		Scopes(scopes.OfferActivePublicTingX()).
		Group("users_advertisers.id").
		Find(&advertisers).Error

	if err != nil {
		return nil, err
	}

	return advertisers, nil
}
