package repositories

import (
	usersModel "go-base-api/app/modules/users/models"
	"go-base-api/app/shared/repositories"

	"gorm.io/gorm"
)

type QuestionRepository struct {
	*repositories.BaseRepository[usersModel.Question]
}

func NewQuestionRepository(db *gorm.DB) *QuestionRepository {
	return &QuestionRepository{
		BaseRepository: repositories.NewBaseRepository[usersModel.Question](db),
	}
}

func (r *QuestionRepository) FindByQuestionNo(questionNo int) (*usersModel.Question, error) {
	var question usersModel.Question
	err := r.BaseRepository.DB.Where("question_no = ?", questionNo).First(&question).Error
	if err != nil {
		return nil, err
	}

	return &question, nil
}

