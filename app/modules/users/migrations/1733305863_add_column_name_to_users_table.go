package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

func UpAddColumnNameToUsersTable(db *gorm.DB) error {
	// Viết câu lệnh SQL để thêm cột "name" vào bảng "users"
	sql := `ALTER TABLE users ADD COLUMN name VARCHAR(255);`
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("failed to add column 'name' to users table: %v", err)
	}
	return nil
}

func DownAddColumnNameToUsersTable(db *gorm.DB) error {
	// Viết câu lệnh SQL để xóa cột "name" khỏi bảng "users"
	sql := `ALTER TABLE users DROP COLUMN name;`
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("failed to drop column 'name' from users table: %v", err)
	}
	return nil
}
