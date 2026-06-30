package models

type UserAdvertiser struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	FirstName string `gorm:"column:firstname" json:"firstname"`
	LastName  string `gorm:"column:lastname" json:"lastname"`
	Email     string `json:"email"`
	Image     string `json:"image"`
}

func (UserAdvertiser) TableName() string {
	return "users_advertisers"
}
