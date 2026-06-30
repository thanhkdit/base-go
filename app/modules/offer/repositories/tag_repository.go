package repositories

import (
	"go-base-api/app/modules/offer/models"
	"go-base-api/app/shared/repositories"
	"gorm.io/gorm"
)

type TagRepository struct {
	*repositories.BaseRepository[models.Tag]
}

func NewTagRepository(db *gorm.DB) *TagRepository {
	return &TagRepository{
		BaseRepository: repositories.NewBaseRepository[models.Tag](db),
	}
}
