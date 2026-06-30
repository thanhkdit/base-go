package services

import (
	"go-base-api/app/modules/user_activity/models"
	"go-base-api/app/modules/user_activity/repositories"
	sharedServices "go-base-api/app/shared/services"
)

type UserActivityService struct {
	BaseService            *sharedServices.BaseService[models.UserActivity]
	UserActivityRepository *repositories.UserActivityRepository
}

// NewUserActivityService initializes a new UserService.
func NewUserActivityService(userActivityRepo *repositories.UserActivityRepository) *UserActivityService {
	return &UserActivityService{
		BaseService:            sharedServices.NewBaseService(userActivityRepo.BaseRepository),
		UserActivityRepository: userActivityRepo,
	}
}
