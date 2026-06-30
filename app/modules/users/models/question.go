package models

// Question represents a question shown during registration.
type Question struct {
	ID         uint   `gorm:"primaryKey"`
	QuestionNo int    `gorm:"column:question_no"`
	PlatformID int    `gorm:"column:platform_id"`
	Lang       string `gorm:"column:lang"`
	Question   string `gorm:"column:question"`
}

func (Question) TableName() string {
	return "questions"
}

// Answer represents a possible answer for a question.
type Answer struct {
	ID         uint   `gorm:"primaryKey"`
	QuestionNo int    `gorm:"column:question_no"`
	AnswerNo   int    `gorm:"column:answer_no"`
	Lang       string `gorm:"column:lang"`
	Answer     string `gorm:"column:answer"`
}

func (Answer) TableName() string {
	return "answers"
}

// UserAffiliateQuestion stores the selected answer of an affiliate on registration.
type UserAffiliateQuestion struct {
	ID         uint `gorm:"primaryKey"`
	UserID     uint `gorm:"column:user_id"`
	QuestionNo int  `gorm:"column:question_no"`
	AnswerNo   int  `gorm:"column:answer_no"`
}

func (UserAffiliateQuestion) TableName() string {
	return "user_affiliate_questions"
}

const (
	AnswerNo1 = 1;
	AnswerNo2 = 2;
	AnswerNo3 = 3;
	AnswerNo4 = 4;
	AnswerNo5 = 5;
	AnswerNo6 = 6;
)