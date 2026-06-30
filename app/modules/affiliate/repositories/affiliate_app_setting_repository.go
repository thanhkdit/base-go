package repositories

import (
	"go-base-api/app/modules/affiliate/models"
	"go-base-api/app/shared/repositories"
	"gorm.io/gorm"
)

type AffiliateAppSettingRepository struct {
	*repositories.BaseRepository[models.AffiliateAppSetting]
}

func NewAffiliateAppSettingRepository(db *gorm.DB) *AffiliateAppSettingRepository {
	return &AffiliateAppSettingRepository{
		BaseRepository: repositories.NewBaseRepository[models.AffiliateAppSetting](db),
	}
}
