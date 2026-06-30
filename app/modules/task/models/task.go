package models

type Task struct {
	ID                   uint    `json:"id" gorm:"primaryKey"`
	Descrision           string  `json:"descrision"`
	Point                float32 `json:"point"`
	DetailTask           string  `json:"detail_task"`
	Link                 string  `json:"link"`
	Created              int64   `json:"created"`
	Classfi              string  `json:"classfi"`
	StatusDinosPointRank uint8   `json:"status_dinos_point_rank"`
	StatusDinosPoint     uint8   `json:"status_dinos_point"`
}

// TableName Table name.
func (Task) TableName() string {
	return "notifications"
}

const (
	TaskReferralID = 5
)
