package services

import (
	"go-base-api/app/modules/setting/models"
	"go-base-api/app/modules/setting/repositories"
	sharedServices "go-base-api/app/shared/services"
)

type SettingService struct {
	BaseService       *sharedServices.BaseService[models.Setting]
	SettingRepository *repositories.SettingRepository
}

// NewSettingService initializes a new UserService.
func NewSettingService(settingRepo *repositories.SettingRepository) *SettingService {
	return &SettingService{
		BaseService:       sharedServices.NewBaseService(settingRepo.BaseRepository),
		SettingRepository: settingRepo,
	}
}
