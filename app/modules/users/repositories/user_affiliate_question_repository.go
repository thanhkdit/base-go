package repositories

import (
	usersModel "go-base-api/app/modules/users/models"
	"go-base-api/app/shared/repositories"

	"gorm.io/gorm"
)

type UserAffiliateQuestionRepository struct {
	*repositories.BaseRepository[usersModel.UserAffiliateQuestion]
}

func NewUserAffiliateQuestionRepository(db *gorm.DB) *UserAffiliateQuestionRepository {
	return &UserAffiliateQuestionRepository{
		BaseRepository: repositories.NewBaseRepository[usersModel.UserAffiliateQuestion](db),
	}
}

func (r *UserAffiliateQuestionRepository) WithTx(tx *gorm.DB) *UserAffiliateQuestionRepository {
	return &UserAffiliateQuestionRepository{
		BaseRepository: r.BaseRepository.WithTx(tx),
	}
}
