package services

import (
	settingRepositories "go-base-api/app/modules/setting/repositories"
	"go-base-api/app/modules/setting_referral/models"
	"go-base-api/app/modules/setting_referral/repositories"
	sharedServices "go-base-api/app/shared/services"
)

type SettingReferralService struct {
	BaseService               *sharedServices.BaseService[models.SettingReferral]
	SettingReferralRepository *repositories.SettingReferralRepository
	SettingRepository         *settingRepositories.SettingRepository
}

// NewSettingReferralService initializes a new UserService.
func NewSettingReferralService(settingReferralRepo *repositories.SettingReferralRepository, settingRepo *settingRepositories.SettingRepository) *SettingReferralService {
	return &SettingReferralService{
		BaseService:               sharedServices.NewBaseService(settingReferralRepo.BaseRepository),
		SettingReferralRepository: settingReferralRepo,
		SettingRepository:         settingRepo,
	}
}

func (s *SettingReferralService) GetSettingReferralsByAffiliateID(affiliateID uint) (*models.SettingReferral, error) {
	settingReferrals, err := s.SettingReferralRepository.FindByAffiliateID(affiliateID)
	if err != nil {
		return nil, err
	}

	return settingReferrals, nil
}
