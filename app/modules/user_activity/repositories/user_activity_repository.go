package repositories

import (
	"go-base-api/app/modules/user_activity/models"
	"go-base-api/app/shared/repositories"

	"gorm.io/gorm"
)

type UserActivityRepository struct {
	*repositories.BaseRepository[models.UserActivity]
}

// NewUserActivityRepository initializes a new UserActivityRepository.
func NewUserActivityRepository(db *gorm.DB) *UserActivityRepository {
	return &UserActivityRepository{
		BaseRepository: repositories.NewBaseRepository[models.UserActivity](db),
	}
}
