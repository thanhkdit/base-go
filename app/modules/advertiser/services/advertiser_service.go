package services

import (
	"go-base-api/app/modules/advertiser/models"
	"go-base-api/app/modules/advertiser/repositories"
	sharedServices "go-base-api/app/shared/services"
)

type AdvertiserService struct {
	*sharedServices.BaseService[models.UserAdvertiser]
	AdvertiserRepository *repositories.AdvertiserRepository
}

func NewAdvertiserService(advertiserRepository *repositories.AdvertiserRepository) *AdvertiserService {
	return &AdvertiserService{
		BaseService:          sharedServices.NewBaseService(advertiserRepository.BaseRepository),
		AdvertiserRepository: advertiserRepository,
	}
}

func (s *AdvertiserService) GetAdvertisersByTag(tagID string) ([]models.UserAdvertiser, error) {
	// Thực hiện JOIN giữa advertisers và offers
	advertisers, err := s.AdvertiserRepository.GetAdvertisersByTag(tagID)

	if err != nil {
		return nil, err
	}

	return advertisers, nil
}
