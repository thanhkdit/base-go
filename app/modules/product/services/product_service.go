package services

import (
	"go-base-api/app/modules/product/models"
	"go-base-api/app/modules/product/repositories"
	sharedServices "go-base-api/app/shared/services"
)

type ProductService struct {
	*sharedServices.BaseService[models.Product]
	ProductRepository *repositories.ProductRepository
}

func NewProductService(productRepository *repositories.ProductRepository) *ProductService {
	return &ProductService{
		BaseService:       sharedServices.NewBaseService(productRepository.BaseRepository),
		ProductRepository: productRepository,
	}
}
