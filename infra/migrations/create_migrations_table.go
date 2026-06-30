package migrations

import (
	"time"

	"gorm.io/gorm"
)

// Struct phản ánh bảng "migrations"
type MigrationRecord struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"unique;size:255"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

func UpCreateMigrationsTable(db *gorm.DB) error {
	// Tạo bảng "migrations" để lưu trữ các file migration đã chạy
	return db.Exec(`
        CREATE TABLE IF NOT EXISTS migrations (
            id BIGINT AUTO_INCREMENT PRIMARY KEY,
            name VARCHAR(255) NOT NULL UNIQUE,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );
    `).Error
}

func DownCreateMigrationsTable(db *gorm.DB) error {
	// Xóa bảng "migrations"
	return db.Exec(`DROP TABLE IF EXISTS migrations;`).Error
}
