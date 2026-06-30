package repositories

import (
	"go-base-api/app/modules/example/models"
	"go-base-api/app/shared/repositories"
	"gorm.io/gorm"
)

type ExampleRepository struct {
	*repositories.BaseRepository[models.Example]
}

func NewExampleRepository(db *gorm.DB) *ExampleRepository {
	return &ExampleRepository{
		BaseRepository: repositories.NewBaseRepository[models.Example](db),
	}
}