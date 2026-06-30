package models

import "time"

type Rank struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	RankID         uint      `json:"rank_id"`
	RankName       string    `json:"rank_name"`
	StartPointRank uint8     `json:"start_point_rank"`
	EndPointRank   uint8     `json:"end_point_rank"`
	Created        time.Time `json:"created"`
	Benefit        string    `json:"benefit"`
	Image          string    `json:"image"`
}

// TableName Table name.
func (Rank) TableName() string {
	return "rank"
}
