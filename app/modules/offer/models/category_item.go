package models

// CategoryGroup maps to the new unified category_groups table (with is_cashback flag).
type CategoryGroup struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	Title      string `json:"title"`
	IsCashback int8   `json:"is_cashback"`
}

func (CategoryGroup) TableName() string {
	return "category_groups"
}

type CategoryItem struct {
	ID             uint            `gorm:"primaryKey" json:"id"`
	Title          string          `json:"title"`
	Image          string          `json:"image"`
	Status         int8            `json:"status"`
	CategoryGroups []CategoryGroup `gorm:"many2many:group_item_relations;foreignKey:ID;joinForeignKey:ItemID;References:ID;joinReferences:GroupID" json:"category_groups"`
}

func (CategoryItem) TableName() string {
	return "category_items"
}
