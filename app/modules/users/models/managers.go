package models

import (
	"go-base-api/core/database"
)

type Managers struct {
	ID                uint   `gorm:"column:id" json:"id"`
	Email             string `gorm:"column:email" json:"email"`
	Phone             string `gorm:"column:phone" json:"phone"`
	Role              string `gorm:"column:role" json:"role"`
	Image             string `gorm:"column:image" json:"image"`
	FirstName         string `gorm:"column:firstname" json:"firstname"`
	LastName          string `gorm:"column:lastname" json:"lastname"`
	ShowEmailForUsers int    `gorm:"column:show_email_for_users" json:"show_email_for_users"`
	Contacts          string `gorm:"column:contacts" json:"contacts"`
}

func (Managers) TableName() string {
	return "users_managers"
}

func FindManagerByEmail(email string) (*Managers, error) {
	var managers Managers

	if err := database.DB.Where("email = ?", email).First(&managers).Error; err != nil {
		return nil, err
	}

	return &managers, nil
}

type UsersManagersAssignment struct {
	UserID      uint      `json:"user_id"`
	UserRole    string    `json:"user_role"`
	ManagerID   uint      `json:"manager_id"`
	ManagerRole string    `json:"manager_role"`
	Manager     *Managers `json:"manager" gorm:"foreignKey:ManagerID"`
}

func (UsersManagersAssignment) TableName() string {
	return "users_managers_assignment"
}

const (
	StatusActive   = 1
	StatusInactive = 0
)
