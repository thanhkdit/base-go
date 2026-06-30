package repositories

import (
	usersModel "go-base-api/app/modules/users/models"
	"go-base-api/app/shared/repositories"

	"gorm.io/gorm"
)

type AnswerRepository struct {
	*repositories.BaseRepository[usersModel.Answer]
}

func NewAnswerRepository(db *gorm.DB) *AnswerRepository {
	return &AnswerRepository{
		BaseRepository: repositories.NewBaseRepository[usersModel.Answer](db),
	}
}

func (r *AnswerRepository) FindByQuestionAndAnswerNo(questionNo, answerNo int) (*usersModel.Answer, error) {
	var answer usersModel.Answer
	err := r.BaseRepository.DB.Where("question_no = ? AND answer_no = ?", questionNo, answerNo).First(&answer).Error
	if err != nil {
		return nil, err
	}

	return &answer, nil
}

