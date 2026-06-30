package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

func UpCreateProductsTable(db *gorm.DB) error {
	sql := "" // Up sql.
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("Failed to run migration create_products_table: %v", err)
	}
	return nil
}

func DownCreateProductsTable(db *gorm.DB) error {
	sql := "" // Down sql.
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("Failed to rollback migration create_products_table: %v", err)
	}
	return nil
}
