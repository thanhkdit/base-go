package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

func UpAddColumnsIDentityToUsersAffiliatesTable(db *gorm.DB) error {
	sql := `
		ALTER TABLE users_affiliates
			ADD COLUMN birth_day DATE NULL COMMENT 'Ngày sinh trên CCCD'
	` // Up sql.
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("Failed to run migration add_columns_identity_to_users_affiliates_table: %v", err)
	}
	return nil
}

func DownAddColumnsIDentityToUsersAffiliatesTable(db *gorm.DB) error {
	sql := `
	ALTER TABLE users_affiliates
		DROP COLUMN birth_day
	`
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("Failed to rollback migration add_columns_identity_to_users_affiliates_table: %v", err)
	}
	return nil
}
