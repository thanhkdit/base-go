package models

type Tag struct {
	ID      uint   `json:"id"`
	Title   string `gorm:"column:title" json:"title"`
	TitleVn string `gorm:"column:title_vn" json:"title_vn"`
	Status  uint8  `json:"status"`
	Sort    uint8  `json:"sort"`
}

func (Tag) TableName() string {
	return "lists_affiliates_tags"
}
