package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

func UpCreateUsersTable(db *gorm.DB) error {
	// Viết SQL thuần để tạo bảng "users"
	sql := `
        CREATE TABLE IF NOT EXISTS users (
            id INT AUTO_INCREMENT PRIMARY KEY,
            email VARCHAR(255) NOT NULL
        );
    `
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("failed to create users table: %v", err)
	}
	return nil
}

func DownCreateUsersTable(db *gorm.DB) error {
	// Viết SQL thuần để xóa bảng "users"
	sql := "DROP TABLE IF EXISTS users;"
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("failed to drop users table: %v", err)
	}
	return nil
}
