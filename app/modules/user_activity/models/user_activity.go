package models

import "time"

type UserActivity struct {
	ID                   uint      `json:"id" gorm:"primaryKey"`
	AffiliateID          uint      `json:"affiliate_id"`
	TaskID               uint      `json:"task_id"`
	GiftID               uint      `json:"gift_id"`
	RulesID              uint      `json:"rules_id"`
	GoalID               uint      `json:"goal_id"`
	Point                float32   `json:"point"`
	Created              time.Time `json:"created"`
	StatusDinosPoint     uint      `json:"status_dinos_point"`
	StatusDinosPointRank uint      `json:"status_dinos_point_rank"`
	TransactionID        string    `json:"transaction_id"`
	InvoiceNumber        string    `json:"invoice_number"`
}

// TableName Table name.
func (UserActivity) TableName() string {
	return "user_activity"
}
