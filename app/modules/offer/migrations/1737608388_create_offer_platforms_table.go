package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

func UpCreateOfferPlatformsTable(db *gorm.DB) error {
	sql := `
		CREATE TABLE offer_platforms (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
			offer_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
			platform_id TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '1: TingX',
			category_id TINYINT UNSIGNED NULL DEFAULT 0 COMMENT '0: Bảo hiểm, 1: Tài chính',
			INDEX idx_offer_id (offer_id),
			INDEX idx_platform_category (platform_id, category_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("Failed to run migration create_offer_platforms_table: %v", err)
	}
	return nil
}

func DownCreateOfferPlatformsTable(db *gorm.DB) error {
	sql := `
		DROP TABLE IF EXISTS offer_platforms;
	`
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("Failed to rollback migration create_offer_platforms_table: %v", err)
	}
	return nil
}
