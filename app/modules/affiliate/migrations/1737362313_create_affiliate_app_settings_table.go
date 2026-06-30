package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

func UpCreateAffiliateAppSettingsTable(db *gorm.DB) error {
	sql := `
	CREATE TABLE IF NOT EXISTS affiliate_app_settings (
		id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		user_id INT NOT NULL,
		notify_enabled BOOLEAN NOT NULL DEFAULT FALSE,
		biometric_auth_enabled BOOLEAN NOT NULL DEFAULT FALSE
	);
	`
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("Failed to run migration create_affiliate_app_settings_table: %v", err)
	}
	return nil
}

func DownCreateAffiliateAppSettingsTable(db *gorm.DB) error {
	sql := `
	DROP TABLE IF EXISTS affiliate_app_settings;
	`
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("Failed to rollback migration create_affiliate_app_settings_table: %v", err)
	}
	return nil
}
