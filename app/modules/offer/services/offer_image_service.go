package services

import (
	"go-base-api/app/modules/offer/models"
	"go-base-api/app/modules/offer/repositories"
)

type OfferImageService struct {
	Repo *repositories.OfferImageRepository
}

func NewOfferImageService(repo *repositories.OfferImageRepository) *OfferImageService {
	return &OfferImageService{Repo: repo}
}

func (s *OfferImageService) GetImagesByOfferID(offerID uint, imageType string) ([]models.OfferImage, error) {
	return s.Repo.GetImagesByOfferID(offerID, imageType)
}
