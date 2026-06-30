package repositories

import (
	"go-base-api/app/modules/setting_referral/models"
	"go-base-api/app/shared/repositories"
	"gorm.io/gorm"
)

type SettingReferralRepository struct {
	*repositories.BaseRepository[models.SettingReferral]
}

// NewSettingReferralRepository initializes a new SettingReferralRepository.
func NewSettingReferralRepository(db *gorm.DB) *SettingReferralRepository {
	// return &SettingReferralRepository{BaseRepository: baseRepo}

	return &SettingReferralRepository{
		BaseRepository: repositories.NewBaseRepository[models.SettingReferral](db),
	}
}

// FindByAffiliateID retrieves SettingReferral records by the affiliate.
func (r *SettingReferralRepository) FindByAffiliateID(affiliateID uint) (*models.SettingReferral, error) {
	var referrals *models.SettingReferral

	err := r.BaseRepository.DB.
		Where("affiliate_id = ?", affiliateID).
		First(&referrals).Error

	if err != nil {
		return nil, err
	}

	return referrals, nil
}
