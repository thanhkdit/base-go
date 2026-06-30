package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

func UpAddColumnPasswordToUsersTable(db *gorm.DB) error {
	// Viết câu lệnh SQL để thêm cột "password" vào bảng "users"
	sql := `ALTER TABLE users ADD COLUMN password VARCHAR(255);`
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("failed to add column 'password' to users table: %v", err)
	}
	return nil
}

func DownAddColumnPasswordToUsersTable(db *gorm.DB) error {
	// Viết câu lệnh SQL để xóa cột "password" khỏi bảng "users"
	sql := `ALTER TABLE users DROP COLUMN password;`
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("failed to drop column 'password' from users table: %v", err)
	}
	return nil
}
