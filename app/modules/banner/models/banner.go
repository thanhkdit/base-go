package models

type Banner struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	Thumb    string `json:"thumb"`
	Link     string `json:"link"`
	Category string `json:"category"`
	Type     string `json:"type"`
	Detail   string `json:"detail"`
	Date     string `json:"date"`
}

func (Banner) TableName() string {
	return "manager_db_banner"
}
