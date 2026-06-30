package repositories

import (
	usersModel "go-base-api/app/modules/users/models"
	"go-base-api/app/shared/repositories"
	"gorm.io/gorm"
)

type UserOtpRepository struct {
	*repositories.BaseRepository[usersModel.UserOtp]
}

// NewUserOtpRepository initializes a new UserOtpRepository.
func NewUserOtpRepository(db *gorm.DB) *UserOtpRepository {
	return &UserOtpRepository{
		BaseRepository: repositories.NewBaseRepository[usersModel.UserOtp](db),
	}
}
