package repositories

import (
	"go-base-api/app/modules/product/models"
	"go-base-api/app/shared/repositories"
	"gorm.io/gorm"
)

type ProductRepository struct {
	*repositories.BaseRepository[models.Product]
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{
		BaseRepository: repositories.NewBaseRepository[models.Product](db),
	}
}
