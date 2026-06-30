package services

import (
	"go-base-api/app/modules/banner/models"
	"go-base-api/app/modules/banner/repositories"
	"go-base-api/app/modules/banner/requests/banner_requests"
	sharedServices "go-base-api/app/shared/services"
)

type BannerService struct {
	*sharedServices.BaseService[models.Banner]
	BannerRepository *repositories.BannerRepository
}

func NewBannerService(bannerRepository *repositories.BannerRepository) *BannerService {
	return &BannerService{
		BaseService:      sharedServices.NewBaseService(bannerRepository.BaseRepository),
		BannerRepository: bannerRepository,
	}
}

func (bs *BannerService) GetBanners(query *banner_requests.ListBannerRequest) ([]models.Banner, int64, error) {
	return bs.BannerRepository.GetBanners(query)
}
