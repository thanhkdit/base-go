package models

type TrackingDomain struct {
	ID     uint   `json:"id" gorm:"primaryKey"`
	Name   string `json:"name"`
	Status int    `json:"status"`
	Sort   int    `json:"sort"`
}

func (TrackingDomain) TableName() string {
	return "tracking_domains"
}

const (
	TrackingDomainStatusActive = 1
)
